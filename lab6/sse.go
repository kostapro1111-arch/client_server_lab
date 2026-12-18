package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"runtime"
	"time"
)

// Metrics — знімок стану процесу.
type Metrics struct {
	Time       string  `json:"time"`
	Goroutines int     `json:"goroutines"`
	AllocMB    float64 `json:"alloc_mb"`
	AllocKB    uint64  `json:"alloc_kb"`
}

func collectMetrics() Metrics {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return Metrics{
		Time:       time.Now().Format(time.RFC3339),
		Goroutines: runtime.NumGoroutine(),
		AllocMB:    math.Round(float64(m.Alloc)/1024/1024*100) / 100,
		AllocKB:    m.Alloc / 1024,
	}
}

// MetricsStreamHandler — SSE-потік метрик: GET /api/v1/metrics/stream.
func MetricsStreamHandler(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	log.Printf("[SSE] Нове підключення клієнта телеметрії: %s", r.RemoteAddr)

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	send := func() bool {
		data, err := json.Marshal(collectMetrics())
		if err != nil {
			return false
		}
		if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}

	// перша подія одразу, щоб клієнт не чекав секунду
	if !send() {
		return
	}

	for {
		select {
		case <-r.Context().Done():
			log.Printf("[SSE] Клієнт %s розірвав з'єднання. Очищення ресурсів виконано.", r.RemoteAddr)
			return
		case <-ticker.C:
			if !send() {
				return
			}
		}
	}
}
