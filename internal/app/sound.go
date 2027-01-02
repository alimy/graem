package app

import (
	"math"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo/audio"
)

func notificationSound() *audio.Sound {
	const (
		rate = 44100
		dur  = 0.22
	)
	n := int(rate * dur)
	samples := make([]float32, n)
	for i := range samples {
		t := float64(i) / rate
		env := math.Sin(math.Pi * t / dur)
		freq := 880.0
		if t > dur/2 {
			freq = 1174.66
		}
		samples[i] = float32(0.16 * env * math.Sin(2*math.Pi*freq*t))
	}
	return audio.NewSound(rate, 1, samples)
}

func notificationSoundFromFile(path string) *audio.Sound {
	path = strings.TrimSpace(path)
	if path != "" {
		if info, err := os.Stat(path); err == nil && info.Size() > 0 && info.Size() <= 8<<20 {
			if data, readErr := os.ReadFile(path); readErr == nil {
				if sound, decodeErr := audio.DecodeSound(data); decodeErr == nil && sound != nil &&
					sound.Duration() > 0 && sound.Duration() <= 15*time.Second {
					return sound
				}
			}
		}
	}
	return notificationSound()
}
