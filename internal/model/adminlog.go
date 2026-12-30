package model

import "time"

type AdminLogEvent struct {
	ID     int64
	Date   time.Time
	Actor  PeerKey
	Target PeerKey
	Kind   string
	Prev   string
	New    string
	Value  bool
	Other  string
}
