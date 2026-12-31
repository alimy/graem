package tg

import (
	"testing"

	"github.com/gotd/td/tg"
)

func TestParseAIComposeTones(t *testing.T) {
	tones := parseAIComposeTones([]tg.AiComposeToneClass{
		&tg.AiComposeToneDefault{Tone: "formal", Title: "Formal", EmojiID: 1},
		&tg.AiComposeTone{ID: 9, AccessHash: 10, Slug: "pirate", Title: "Pirate"},
	})
	if len(tones) != 2 || tones[0].Kind != "default" || tones[0].Tone != "formal" || tones[0].Title != "Formal" ||
		tones[1].Kind != "custom" || tones[1].ID != 9 || tones[1].Slug != "pirate" {
		t.Fatalf("tones = %+v", tones)
	}
}
