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

func TestParseInputAIComposeStyle(t *testing.T) {
	raw := tg.InputAiComposeStyle{}
	raw.SetProofread(true)
	raw.SetEmojify(true)
	raw.SetToLang("zh")
	raw.SetTone(&tg.InputAiComposeToneDefault{Tone: "formal"})
	style := parseInputAIComposeStyle(raw)
	if style == nil || !style.Proofread || !style.Emojify || style.TranslateTo != "zh" ||
		style.Tone == nil || style.Tone.Kind != "default" || style.Tone.Tone != "formal" {
		t.Fatalf("style = %+v", style)
	}
	out := inputAIComposeStyle(*style)
	if !out.GetProofread() || !out.GetEmojify() {
		t.Fatalf("out = %+v", out)
	}
	if lang, ok := out.GetToLang(); !ok || lang != "zh" {
		t.Fatalf("out lang = %q %v", lang, ok)
	}
	if tone, ok := out.GetTone(); !ok {
		t.Fatal("tone missing")
	} else if def, ok := tone.(*tg.InputAiComposeToneDefault); !ok || def.Tone != "formal" {
		t.Fatalf("tone = %+v", tone)
	}
}
