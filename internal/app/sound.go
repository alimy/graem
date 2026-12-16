package app

import (
	"math"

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
