package model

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
