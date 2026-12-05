//go:build !windows && !linux

package telemetry

import "time"

// Pe alte sisteme memoria rezidentă și timpul de procesor lipsesc din raport.
func memory() (current, peak float64) { return 0, 0 }

func cpuTime() time.Duration { return 0 }
