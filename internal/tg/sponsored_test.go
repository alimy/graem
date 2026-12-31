package tg

import (
	"testing"

	"github.com/gotd/td/tg"
)

func TestParseSponsoredMessage(t *testing.T) {
	c := &Client{}
	raw := tg.SponsoredMessage{
		RandomID:       []byte{1, 2},
		URL:            "https://example.com",
		Title:          "Acme",
		Message:        "Try it",
		ButtonText:     "Open",
		Recommended:    true,
		CanReport:      true,
		SponsorInfo:    "Sponsor",
		AdditionalInfo: "Info",
	}
	raw.Entities = []tg.MessageEntityClass{&tg.MessageEntityBold{Offset: 0, Length: 3}}
	msg := c.parseSponsoredMessage(raw, newEntitySet(0))
	if string(msg.RandomID) != "\x01\x02" || msg.URL != raw.URL || msg.Title != raw.Title ||
		msg.Text != raw.Message || msg.ButtonText != raw.ButtonText || !msg.Recommended || !msg.CanReport ||
		msg.SponsorInfo != raw.SponsorInfo || msg.AdditionalInfo != raw.AdditionalInfo ||
		len(msg.Entities) != 1 || msg.Entities[0].Offset != 0 || msg.Entities[0].Length != 3 {
		t.Fatalf("sponsored message = %+v", msg)
	}
}
