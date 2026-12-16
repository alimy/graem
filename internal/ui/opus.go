package appui

import (
	"bytes"
	"context"
	"os/exec"
	"time"
)

func isOggOpus(data []byte) bool {
	if len(data) < 8 || string(data[:4]) != "OggS" {
		return false
	}
	head := data
	if len(head) > 4096 {
		head = head[:4096]
	}
	return bytes.Contains(head, []byte("OpusHead"))
}

func transcodeOggOpus(data []byte) ([]byte, error) {
	if !isOggOpus(data) {
		return data, nil
	}
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return data, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, ffmpeg,
		"-hide_banner", "-loglevel", "error",
		"-i", "pipe:0",
		"-f", "wav", "-acodec", "pcm_s16le",
		"pipe:1",
	)
	cmd.Stdin = bytes.NewReader(data)
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		return data, err
	}
	return out, nil
}
