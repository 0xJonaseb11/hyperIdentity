//go:build loadtest

package load_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/0xJonaseb11/hyperIdentity/internal/api/handler"
)

func TestHealthLoadGate(t *testing.T) {
	mux := http.NewServeMux()
	health := handler.NewHealthHandler(func(*http.Request) error { return nil })
	mux.HandleFunc("GET /health", health.Health)

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	minRPS := 500.0
	maxP99Ms := 50.0
	if v := os.Getenv("LOAD_MIN_RPS"); v != "" {
		if _, err := fmt.Sscanf(v, "%f", &minRPS); err != nil {
			t.Fatalf("invalid LOAD_MIN_RPS: %v", err)
		}
	}
	if v := os.Getenv("LOAD_MAX_P99_MS"); v != "" {
		if _, err := fmt.Sscanf(v, "%f", &maxP99Ms); err != nil {
			t.Fatalf("invalid LOAD_MAX_P99_MS: %v", err)
		}
	}

	const (
		workers  = 20
		duration = 2 * time.Second
	)

	var total int64
	latencies := make([]time.Duration, 0, 4096)
	var mu sync.Mutex

	deadline := time.Now().Add(duration)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			client := server.Client()
			for time.Now().Before(deadline) {
				start := time.Now()
				resp, err := client.Get(server.URL + "/health")
				if err != nil {
					continue
				}
				_ = resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					continue
				}
				atomic.AddInt64(&total, 1)
				mu.Lock()
				latencies = append(latencies, time.Since(start))
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if len(latencies) == 0 {
		t.Fatal("no successful requests recorded")
	}

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	p99 := latencies[int(float64(len(latencies))*0.99)]
	rps := float64(total) / duration.Seconds()

	t.Logf("load results: rps=%.0f p99=%s requests=%d", rps, p99, total)

	if rps < minRPS {
		t.Fatalf("rps %.0f below gate %.0f", rps, minRPS)
	}
	if float64(p99.Milliseconds()) > maxP99Ms {
		t.Fatalf("p99 %s above gate %.0fms", p99, maxP99Ms)
	}
}
