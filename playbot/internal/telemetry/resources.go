package telemetry

import (
	"context"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"time"
)

const sampleEvery = 250 * time.Millisecond

// resources ține ce are nevoie de la o citire la alta.
type resources struct {
	heap []float64 // MB, la fiecare citire
}

func readRuntime() (heapMB, allocMB float64, allocs, gcCycles uint64) {
	s := []metrics.Sample{
		{Name: "/memory/classes/heap/objects:bytes"},
		{Name: "/gc/heap/allocs:bytes"},
		{Name: "/gc/heap/allocs:objects"},
		{Name: "/gc/cycles/total:gc-cycles"},
	}
	metrics.Read(s)
	const mb = 1 << 20
	return float64(s[0].Value.Uint64()) / mb, float64(s[1].Value.Uint64()) / mb, s[2].Value.Uint64(), s[3].Value.Uint64()
}

// SampleResources măsoară procesul până la anularea ctx, apoi scrie totalurile.
// Întoarce un canal închis când a terminat.
func (r *Recorder) SampleResources(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	if r == nil {
		close(done)
		return done
	}
	r.Set("proc.goroutines_start", float64(runtime.NumGoroutine()))
	began := time.Now()
	firstCPU := cpuTime()
	go func() {
		defer close(done)
		ticker := time.NewTicker(sampleEvery)
		defer ticker.Stop()
		lastCPU, lastTime := firstCPU, began
		for {
			select {
			case <-ctx.Done():
				r.finishResources(began, firstCPU)
				return
			case now := <-ticker.C:
				heap, _, _, _ := readRuntime()
				r.res.heap = append(r.res.heap, heap)
				r.Max("mem.heap_peak_mb", heap)
				r.Max("proc.goroutines_peak", float64(runtime.NumGoroutine()))
				if rss, peak := memory(); peak > 0 {
					r.Max("mem.rss_peak_mb", peak)
					r.Sample("mem.rss_mb", rss)
				}
				// Procentul de procesor se citește pe ferestre de cel puțin o secundă:
				// pe Windows ceasul de procesor avansează în pași de ~16 ms.
				if window := now.Sub(lastTime); window >= time.Second {
					cpu := cpuTime()
					r.Max("cpu.peak_percent", 100*float64(cpu-lastCPU)/float64(window))
					lastCPU, lastTime = cpu, now
				}
			}
		}
	}()
	return done
}

func (r *Recorder) finishResources(began time.Time, firstCPU time.Duration) {
	heap, allocMB, allocs, cycles := readRuntime()
	used := cpuTime() - firstCPU
	r.Set("cpu.seconds", used.Seconds())
	if wall := time.Since(began); wall > 0 {
		r.Set("cpu.avg_percent", 100*float64(used)/float64(wall))
		r.Set("mem.alloc_mb_per_s", allocMB/wall.Seconds())
	}
	r.Set("mem.alloc_mb", allocMB)
	r.Set("mem.allocs", float64(allocs))
	r.Set("mem.heap_end_mb", heap)
	r.Set("gc.cycles", float64(cycles))
	var gc debug.GCStats
	debug.ReadGCStats(&gc)
	r.Set("gc.pause_total_ms", float64(gc.PauseTotal)/float64(time.Millisecond))
	for _, p := range gc.Pause {
		r.Max("gc.pause_max_ms", float64(p)/float64(time.Millisecond))
	}
	if _, peak := memory(); peak > 0 {
		r.Max("mem.rss_peak_mb", peak)
	}
	// Creșterea: media ultimului sfert minus media primului sfert.
	if q := len(r.res.heap) / 4; q > 0 {
		r.Set("mem.heap_growth_mb", Summarize(r.res.heap[len(r.res.heap)-q:]).Mean-Summarize(r.res.heap[:q]).Mean)
	}
}
