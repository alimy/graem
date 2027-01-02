package app

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func testWAV(duration time.Duration) []byte {
	const rate = 8000
	frames := int(float64(rate) * duration.Seconds())
	dataSize := frames * 2
	var buf bytes.Buffer
	writeU32 := func(v uint32) { _ = binary.Write(&buf, binary.LittleEndian, v) }
	writeU16 := func(v uint16) { _ = binary.Write(&buf, binary.LittleEndian, v) }
	buf.WriteString("RIFF")
	writeU32(uint32(36 + dataSize))
	buf.WriteString("WAVEfmt ")
	writeU32(16)
	writeU16(1)
	writeU16(1)
	writeU32(rate)
	writeU32(rate * 2)
	writeU16(2)
	writeU16(16)
	buf.WriteString("data")
	writeU32(uint32(dataSize))
	for i := 0; i < frames; i++ {
		buf.Write([]byte{0, 0})
	}
	return buf.Bytes()
}

func TestNotificationSoundFromFile(t *testing.T) {
	defaultSound := notificationSoundFromFile("")
	if defaultSound == nil || defaultSound.Duration() <= 0 {
		t.Fatalf("default sound = %v", defaultSound)
	}
	if fallback := notificationSoundFromFile("/does/not/exist.wav"); fallback == nil || fallback.Duration() != defaultSound.Duration() {
		t.Fatalf("invalid sound fallback = %v", fallback)
	}
	path := filepath.Join(t.TempDir(), "custom.wav")
	if err := os.WriteFile(path, testWAV(100*time.Millisecond), 0o600); err != nil {
		t.Fatal(err)
	}
	custom := notificationSoundFromFile(path)
	if custom == nil || custom.Duration() < 80*time.Millisecond || custom.Duration() > 130*time.Millisecond {
		t.Fatalf("custom sound = %v", custom)
	}
}

func TestRingtoneSoundFromFile(t *testing.T) {
	defaultRing := ringtoneSoundFromFile("")
	if defaultRing == nil || defaultRing.Duration() <= 0 {
		t.Fatalf("default ringtone = %v", defaultRing)
	}
	path := filepath.Join(t.TempDir(), "ring.wav")
	if err := os.WriteFile(path, testWAV(200*time.Millisecond), 0o600); err != nil {
		t.Fatal(err)
	}
	custom := ringtoneSoundFromFile(path)
	if custom == nil || custom.Duration() < 150*time.Millisecond || custom.Duration() > 260*time.Millisecond {
		t.Fatalf("custom ringtone = %v", custom)
	}
}
