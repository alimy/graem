package model

type GroupPermissions struct {
	SendMessages bool
	SendMedia    bool
	SendStickers bool
	SendGifs     bool
	SendInline   bool
	EmbedLinks   bool
	SendPolls    bool
	ChangeInfo   bool
	InviteUsers  bool
	PinMessages  bool
	ManageTopics bool
}

func DefaultGroupPermissions() GroupPermissions {
	return GroupPermissions{
		SendMessages: true,
		SendMedia:    true,
		SendStickers: true,
		SendGifs:     true,
		SendInline:   true,
		EmbedLinks:   true,
		SendPolls:    true,
		ChangeInfo:   true,
		InviteUsers:  true,
		PinMessages:  true,
		ManageTopics: true,
	}
}
