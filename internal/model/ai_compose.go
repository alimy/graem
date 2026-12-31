package model

type AIComposeTone struct {
	Kind       string
	Tone       string
	ID         int64
	AccessHash int64
	Slug       string
	Title      string
	EmojiID    int64
}

type AIComposeStyle struct {
	Proofread   bool
	Emojify     bool
	TranslateTo string
	Tone        *AIComposeTone
}

func (s AIComposeStyle) Empty() bool {
	return !s.Proofread && !s.Emojify && s.TranslateTo == "" && s.Tone == nil
}
