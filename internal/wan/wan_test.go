package wan

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEvaluateHealthStatus(t *testing.T) {
	allOK := []HealthStep{
		{OK: true, RTTMs: 1.2},
		{OK: true, RTTMs: 8.5},
		{OK: true, RTTMs: 12.0},
		{OK: true, RTTMs: 9.0},
		{OK: true, RTTMs: 45.0},
	}
	st, _ := EvaluateHealthStatus(allOK)
	if st != "healthy" {
		t.Fatalf("expected healthy, got %s", st)
	}

	ispDown := []HealthStep{
		{OK: true, RTTMs: 1.1},
		{OK: false},
		{OK: false},
		{OK: false},
		{OK: false},
	}
	st, msg := EvaluateHealthStatus(ispDown)
	if st != "offline" || !strings.Contains(msg, "ISP") {
		t.Fatalf("expected offline ISP diagnosis, got %s: %s", st, msg)
	}

	dnsDown := []HealthStep{
		{OK: true, RTTMs: 1.1},
		{OK: true, RTTMs: 8.0},
		{OK: true, RTTMs: 10.0},
		{OK: false},
		{OK: false},
	}
	st, msg = EvaluateHealthStatus(dnsDown)
	if st != "degraded" || !strings.Contains(msg, "DNS") {
		t.Fatalf("expected degraded DNS diagnosis, got %s: %s", st, msg)
	}
}

func TestProbeEndpointWithMockHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, "<html><head><title>WAN Probe OK</title></head><body>ok</body></html>")
	}))
	defer srv.Close()

	res := ProbeEndpoint(context.Background(), srv.URL, 0)
	if !res.Reachable || res.HTTPStatus != 200 || res.HTTPTitle != "WAN Probe OK" {
		t.Fatalf("unexpected ProbeEndpoint result: %+v", res)
	}
}
