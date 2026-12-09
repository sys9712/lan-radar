package network

import "testing"

func TestBuildMagicPacket(t *testing.T) {
	pkt, err := BuildMagicPacket("00:11:32:aa:bb:cc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pkt) != 102 {
		t.Fatalf("expected 102 bytes, got %d", len(pkt))
	}
	for i := 0; i < 6; i++ {
		if pkt[i] != 0xFF {
			t.Fatalf("expected 0xFF sync header at %d, got 0x%X", i, pkt[i])
		}
	}
	if pkt[6] != 0x00 || pkt[7] != 0x11 || pkt[8] != 0x32 || pkt[9] != 0xAA || pkt[10] != 0xBB || pkt[11] != 0xCC {
		t.Fatalf("unexpected MAC payload in Magic Packet")
	}
	if _, err := BuildMagicPacket("invalid-mac"); err == nil {
		t.Fatalf("expected error for invalid MAC")
	}
}
