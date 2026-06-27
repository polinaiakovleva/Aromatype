package integration

import (
	"net/http"
	"sort"
	"testing"
	"time"
)

const (
	latencyN         = 50
	latencyThreshold = 200 * time.Millisecond
)

func measureP95(t *testing.T, method, path, token string) time.Duration {
	t.Helper()
	client := &http.Client{Timeout: 5 * time.Second}
	latencies := make([]time.Duration, latencyN)
	for i := range latencies {
		req, _ := http.NewRequest(method, srv.URL+path, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		start := time.Now()
		resp, err := client.Do(req)
		latencies[i] = time.Since(start)
		if err != nil {
			t.Fatalf("request %d failed: %v", i, err)
		}
		resp.Body.Close()
	}
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	return latencies[int(float64(len(latencies))*0.95)]
}

func TestLatency_Health(t *testing.T) {
	if p95 := measureP95(t, "GET", "/api/v1/health", ""); p95 > latencyThreshold {
		t.Errorf("QR-01: GET /api/v1/health p95=%v exceeds %v", p95, latencyThreshold)
	}
}

func TestLatency_ListPerfumes(t *testing.T) {
	if p95 := measureP95(t, "GET", "/api/v1/perfumes", ""); p95 > latencyThreshold {
		t.Errorf("QR-01: GET /api/v1/perfumes p95=%v exceeds %v", p95, latencyThreshold)
	}
}

func TestLatency_WebCart_Authenticated(t *testing.T) {
	token := validJWT(99001)
	if p95 := measureP95(t, "GET", "/api/web/cart", token); p95 > latencyThreshold {
		t.Errorf("QR-01: GET /api/web/cart p95=%v exceeds %v", p95, latencyThreshold)
	}
}
