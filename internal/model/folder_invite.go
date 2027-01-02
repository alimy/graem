package model

type FolderInvite struct {
	Title    string
	Emoticon string
	Peers    []*Peer
	Already  bool
	FilterID int
}
