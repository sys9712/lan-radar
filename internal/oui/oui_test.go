package oui

import "testing"

func TestNormalizeAndLookup(t *testing.T) {
	if got := NormalizeMAC("00-11-32-aa-bb-cc"); got != "00:11:32:AA:BB:CC" {
		t.Fatalf("unexpected normalized MAC: %q", got)
	}
	if got := Lookup("00:11:32:AA:BB:CC"); got != "Synology" {
		t.Fatalf("expected Synology, got %q", got)
	}
	if got := Lookup("B8:27:EB:12:34:56"); got != "Raspberry Pi" {
		t.Fatalf("expected Raspberry Pi, got %q", got)
	}
	// Locally administered MAC (0x02 bit set in first octet)
	if got := Lookup("02:11:22:33:44:55"); got != "Private / Randomized MAC" {
		t.Fatalf("expected Private / Randomized MAC, got %q", got)
	}
}
