package tg

import (
	"context"
	"fmt"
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

func parseInputAIComposeTone(raw tg.InputAiComposeToneClass) *model.AIComposeTone {
	switch tone := raw.(type) {
	case *tg.InputAiComposeToneDefault:
		return &model.AIComposeTone{Kind: "default", Tone: tone.Tone}
	case *tg.InputAiComposeToneID:
		return &model.AIComposeTone{Kind: "custom", ID: tone.ID, AccessHash: tone.AccessHash}
	case *tg.InputAiComposeToneSlug:
		return &model.AIComposeTone{Kind: "custom", Slug: tone.Slug}
	default:
		return nil
	}
}

func parseInputAIComposeStyle(raw tg.InputAiComposeStyle) *model.AIComposeStyle {
	style := model.AIComposeStyle{}
	style.Proofread = raw.GetProofread()
	style.Emojify = raw.GetEmojify()
	if value, ok := raw.GetToLang(); ok {
		style.TranslateTo = value
	}
	if tone, ok := raw.GetTone(); ok {
		style.Tone = parseInputAIComposeTone(tone)
	}
	if style.Empty() {
		return nil
	}
	return &style
}

func inputAIComposeTone(tone model.AIComposeTone) tg.InputAiComposeToneClass {
	switch {
	case tone.Kind == "default" && tone.Tone != "":
		return &tg.InputAiComposeToneDefault{Tone: tone.Tone}
	case tone.Slug != "":
		return &tg.InputAiComposeToneSlug{Slug: tone.Slug}
	case tone.ID != 0:
		return &tg.InputAiComposeToneID{ID: tone.ID, AccessHash: tone.AccessHash}
	default:
		return nil
	}
}

func inputAIComposeStyle(style model.AIComposeStyle) tg.InputAiComposeStyle {
	raw := tg.InputAiComposeStyle{}
	raw.SetProofread(style.Proofread)
	raw.SetEmojify(style.Emojify)
	if style.TranslateTo != "" {
		raw.SetToLang(style.TranslateTo)
	}
	if style.Tone != nil {
		if tone := inputAIComposeTone(*style.Tone); tone != nil {
			raw.SetTone(tone)
		}
	}
	return raw
}

func (c *Client) SetAIChatStyle(peer *model.Peer, style *model.AIComposeStyle) error {
	if !c.ready.Load() || peer == nil {
		return errString("AI chat style is unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req := &tg.AicomposeSetChatStyleRequest{Peer: input}
	if style != nil && !style.Empty() {
		req.SetStyle(inputAIComposeStyle(*style))
	}
	req.SetFlags()
	if _, err := c.api.AicomposeSetChatStyle(ctx, req); err != nil {
		return err
	}
	return nil
}

func (c *Client) ComposeWithAIStyle(text string, style model.AIComposeStyle) (string, error) {
	if !c.ready.Load() || strings.TrimSpace(text) == "" {
		return "", errString("AI compose is unavailable")
	}
	if style.Empty() {
		return "", fmt.Errorf("AI compose style is empty")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	req := &tg.MessagesComposeMessageWithAIRequest{Text: tg.TextWithEntities{Text: text}}
	if style.Proofread {
		req.SetProofread(true)
	}
	if style.Emojify {
		req.SetEmojify(true)
	}
	if style.TranslateTo != "" {
		req.SetTranslateToLang(style.TranslateTo)
	}
	if style.Tone != nil {
		if tone := inputAIComposeTone(*style.Tone); tone != nil {
			req.SetTone(tone)
		}
	}
	req.SetFlags()
	res, err := c.api.MessagesComposeMessageWithAI(ctx, req)
	if err != nil {
		return "", err
	}
	return res.ResultText.Text, nil
}

func (c *Client) CreateAIComposeTone(title, prompt string) (model.AIComposeTone, error) {
	title = strings.TrimSpace(title)
	prompt = strings.TrimSpace(prompt)
	if !c.ready.Load() || title == "" || prompt == "" {
		return model.AIComposeTone{}, errString("AI compose tone is invalid")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req := &tg.AicomposeCreateToneRequest{Title: title, Prompt: prompt}
	req.SetFlags()
	res, err := c.api.AicomposeCreateTone(ctx, req)
	if err != nil {
		return model.AIComposeTone{}, err
	}
	tones := parseAIComposeTones([]tg.AiComposeToneClass{res})
	if len(tones) == 0 {
		return model.AIComposeTone{}, errString("AI compose tone was not created")
	}
	return tones[0], nil
}

func (c *Client) DeleteAIComposeTone(tone model.AIComposeTone) error {
	if !c.ready.Load() || tone.Kind != "custom" {
		return errString("AI compose tone is unavailable")
	}
	input := inputAIComposeTone(tone)
	if input == nil {
		return errString("AI compose tone is unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err := c.api.AicomposeDeleteTone(ctx, input); err != nil {
		return err
	}
	return nil
}
