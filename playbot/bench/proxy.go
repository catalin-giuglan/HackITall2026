// Un intermediar TCP între boții noștri și server: adaugă întârziere și taie
// periodic fluxul de evenimente, ca pe o rețea Wi-Fi proastă.
package main

import (
	"bytes"
	"context"
	"net"
	"strings"
	"sync"
	"time"
)

type proxy struct {
	target  string
	oneWay  time.Duration
	mu      sync.Mutex
	streams map[net.Conn]bool // conexiunile pe care curge /stream
	cuts    int
}

// startProxy ascultă pe un port local și întoarce adresa de dat boților.
func startProxy(ctx context.Context, server string, latency, cutEvery time.Duration) (*proxy, string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, "", err
	}
	p := &proxy{target: strings.TrimPrefix(server, "http://"), oneWay: latency / 2, streams: make(map[net.Conn]bool)}
	go func() {
		<-ctx.Done()
		l.Close()
		p.cut()
	}()
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go p.serve(ctx, conn)
		}
	}()
	if cutEvery > 0 {
		go func() {
			ticker := time.NewTicker(cutEvery)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					p.cut()
				}
			}
		}()
	}
	return p, "http://" + l.Addr().String(), nil
}

// cut închide toate conexiunile de flux deschise.
func (p *proxy) cut() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for conn := range p.streams {
		conn.Close()
		delete(p.streams, conn)
		p.cuts++
	}
}

func (p *proxy) serve(ctx context.Context, client net.Conn) {
	defer client.Close()
	upstream, err := net.Dial("tcp", p.target)
	if err != nil {
		return
	}
	defer upstream.Close()
	defer func() {
		p.mu.Lock()
		delete(p.streams, client)
		p.mu.Unlock()
	}()

	done := make(chan struct{}, 2)
	go func() {
		p.pipe(ctx, upstream, client, func(first []byte) {
			if bytes.HasPrefix(first, []byte("GET /stream")) {
				p.mu.Lock()
				p.streams[client] = true
				p.mu.Unlock()
			}
		})
		done <- struct{}{}
	}()
	go func() {
		p.pipe(ctx, client, upstream, nil)
		done <- struct{}{}
	}()
	<-done // o parte s-a închis; defer-urile o închid și pe cealaltă
}

type chunk struct {
	data []byte
	due  time.Time
}

// pipe mută octeții de la src la dst, fiecare bucată întârziată cu oneWay de la
// sosire: întârzierea nu se adună de la o bucată la alta.
func (p *proxy) pipe(ctx context.Context, dst, src net.Conn, inspect func([]byte)) {
	queue := make(chan chunk, 1024)
	go func() {
		defer close(queue)
		for {
			buffer := make([]byte, 16<<10)
			n, err := src.Read(buffer)
			if n > 0 {
				if inspect != nil {
					inspect(buffer[:n])
				}
				select {
				case queue <- chunk{buffer[:n], time.Now().Add(p.oneWay)}:
				case <-ctx.Done():
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	for c := range queue {
		if wait := time.Until(c.due); wait > 0 {
			time.Sleep(wait)
		}
		if _, err := dst.Write(c.data); err != nil {
			src.Close()
			for range queue {
			}
			return
		}
	}
}
