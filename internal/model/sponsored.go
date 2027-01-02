package model

import "time"

type SponsoredMessage struct {
	RandomID       []byte
	URL            string
	Title          string
	Text           string
	Entities       []Entity
	Media          Media
	ButtonText     string
	SponsorInfo    string
	AdditionalInfo string
	Recommended    bool
	CanReport      bool
}

type SponsoredMessages struct {
	PostsBetween int
	Messages     []SponsoredMessage
}

func NewSponsoredMessage(peer PeerKey, sp SponsoredMessage) *Message {
	m := NewMessage()
	m.Peer = peer
	m.From = peer
	m.Date = time.Now()
	m.Text = sp.Text
	m.Entities = append([]Entity(nil), sp.Entities...)
	m.Media = sp.Media
	m.Sponsored = true
	copy := sp
	m.SponsoredData = &copy
	return m
}

const (
	SponsoredReportChooseOption = iota + 1
	SponsoredReportReported
	SponsoredReportAdsHidden
)

type SponsoredReportOption struct {
	Text   string
	Option []byte
}

type SponsoredReportResult struct {
	Kind    int
	Title   string
	Options []SponsoredReportOption
}
