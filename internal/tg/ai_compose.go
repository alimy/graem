package tg

import (
	"context"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func parseAIComposeTones(raw []tg.AiComposeToneClass) []model.AIComposeTone {
	out := make([]model.AIComposeTone, 0, len(raw))
	for _, item := range raw {
		switch tone := item.(type) {
		case *tg.AiComposeToneDefault:
			out = append(out, model.AIComposeTone{
				Kind: "default", Tone: tone.Tone, Title: tone.Title, EmojiID: tone.EmojiID,
			})
		case *tg.AiComposeTone:
			out = append(out, model.AIComposeTone{
				Kind: "custom", ID: tone.ID, AccessHash: tone.AccessHash, Slug: tone.Slug,
				Title: tone.Title, EmojiID: tone.EmojiID,
			})
		}
	}
	return out
}

func (c *Client) LoadAIComposeTones() ([]model.AIComposeTone, error) {
	if !c.ready.Load() {
		return nil, errString("AI compose tones are unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.AicomposeGetTones(ctx, 0)
	if err != nil {
		return nil, err
	}
	switch tones := res.(type) {
	case *tg.AicomposeTones:
		return parseAIComposeTones(tones.Tones), nil
	default:
		return nil, nil
	}
}

func (c *Client) ComposeWithAITone(text string, tone model.AIComposeTone) (string, error) {
	if !c.ready.Load() || strings.TrimSpace(text) == "" {
		return "", errString("AI compose is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	req := &tg.MessagesComposeMessageWithAIRequest{
		Text: tg.TextWithEntities{Text: text},
	}
	switch {
	case tone.Kind == "default" && tone.Tone != "":
		req.SetTone(&tg.InputAiComposeToneDefault{Tone: tone.Tone})
	case tone.Slug != "":
		req.SetTone(&tg.InputAiComposeToneSlug{Slug: tone.Slug})
	case tone.ID != 0:
		req.SetTone(&tg.InputAiComposeToneID{ID: tone.ID, AccessHash: tone.AccessHash})
	default:
		return "", errString("AI compose tone is invalid")
	}
	req.SetFlags()
	res, err := c.api.MessagesComposeMessageWithAI(ctx, req)
	if err != nil {
		return "", err
	}
	return res.ResultText.Text, nil
}
