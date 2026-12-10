package scanner

import "testing"

func TestParseTracerouteOutput(t *testing.T) {
	sample := `traceroute to 8.8.8.8 (8.8.8.8), 15 hops max, 60 byte packets
 1  192.168.1.1  1.123 ms
 2  *
 3  10.0.0.1  8.45 ms
 4  8.8.8.8  14.20 ms`

	hops := ParseTracerouteOutput(sample)
	if len(hops) != 4 {
		t.Fatalf("expected 4 hops, got %d (%+v)", len(hops), hops)
	}
	if hops[0].IP != "192.168.1.1" || hops[0].RTTMs != 1.12 {
		t.Fatalf("unexpected hop 1: %+v", hops[0])
	}
	if !hops[1].Timeout {
		t.Fatalf("expected hop 2 timeout: %+v", hops[1])
	}
	if hops[3].IP != "8.8.8.8" || hops[3].RTTMs != 14.2 {
		t.Fatalf("unexpected hop 4: %+v", hops[3])
	}
}
