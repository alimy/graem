package appui

import "testing"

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
