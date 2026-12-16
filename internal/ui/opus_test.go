package appui

import (
	"testing"

	"github.com/alimy/graem/internal/model"
)

func TestOggOpusDetection(t *testing.T) {
	opus := append([]byte("OggS\x00\x02"), []byte("....OpusHead....")...)
	if !isOggOpus(opus) {
		t.Fatal("Ogg Opus not detected")
	}
	if isOggOpus([]byte("OggS\x00\x02....vorbis....")) {
		t.Fatal("Ogg Vorbis detected as Opus")
	}
	if isOggOpus([]byte("ID3audio")) {
		t.Fatal("MP3 detected as Opus")
	}
}

func TestGIFSize(t *testing.T) {
	w, h := gifSize(model.Media{})
	if w != 240 || h != 180 {
		t.Fatalf("default gif size = %v %v", w, h)
	}
	w, h = gifSize(model.Media{Width: 640, Height: 480})
	if w != 320 || h != 240 {
		t.Fatalf("scaled gif size = %v %v", w, h)
	}
}
