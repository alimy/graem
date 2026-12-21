package tg

import "testing"

func TestDecodeWaveform(t *testing.T) {
	values := []uint8{0, 31, 16, 1, 30, 7, 22}
	data := make([]byte, (len(values)*5+7)/8)
	for i, value := range values {
		for bit := 0; bit < 5; bit++ {
			pos := i*5 + bit
			if value>>bit&1 != 0 {
				data[pos/8] |= 1 << (pos % 8)
			}
		}
	}
	got := decodeWaveform(data)
	if len(got) < len(values) {
		t.Fatalf("decoded %d values, want at least %d", len(got), len(values))
	}
	for i, want := range values {
		if got[i] != want {
			t.Fatalf("value %d = %d, want %d", i, got[i], want)
		}
	}
	if decodeWaveform(nil) != nil {
		t.Fatal("nil waveform should decode to nil")
	}
}
