package model

type ReactionNotifyFrom uint8

const (
	ReactionNotifyNone ReactionNotifyFrom = iota
	ReactionNotifyContacts
	ReactionNotifyAll
)

func (f ReactionNotifyFrom) String() string {
	switch f {
	case ReactionNotifyContacts:
		return "contacts"
	case ReactionNotifyAll:
		return "all"
	default:
		return "none"
	}
}

func ParseReactionNotifyFrom(value string) ReactionNotifyFrom {
	switch value {
	case "contacts":
		return ReactionNotifyContacts
	case "all":
		return ReactionNotifyAll
	default:
		return ReactionNotifyNone
	}
}

type ReactionNotifySettings struct {
	MessagesFrom  ReactionNotifyFrom
	StoriesFrom   ReactionNotifyFrom
	PollVotesFrom ReactionNotifyFrom
	ShowPreviews  bool
}
