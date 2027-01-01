package model

import "time"

type PollVoter struct {
	Peer   *Peer
	Option []byte
	Date   time.Time
}
