package model

import (
	"time"
)

type SearchFilter string

const (
	SearchFilterAll    SearchFilter = "all"
	SearchFilterPhotos SearchFilter = "photos"
	SearchFilterVideos SearchFilter = "videos"
	SearchFilterMedia  SearchFilter = "media"
	SearchFilterFiles  SearchFilter = "files"
	SearchFilterLinks  SearchFilter = "links"
	SearchFilterVoice  SearchFilter = "voice"
	SearchFilterAudio  SearchFilter = "audio"
)

// ForwardOptions are the choices made in a forward dialog.
type ForwardOptions struct {
	DropAuthor   bool
	DropCaptions bool
	Silent       bool
}

type SearchOptions struct {
	Filter   SearchFilter
	From     PeerKey
	MinDate  time.Time
	MaxDate  time.Time
	FolderID int
}

type JoinRequest struct {
	User  *Peer
	About string
	Date  time.Time
}

type ExportedInvite struct {
	Link          string
	Title         string
	Revoked       bool
	Permanent     bool
	RequestNeeded bool
	Usage         int
	UsageLimit    int
	Requested     int
	Date          time.Time
	ExpireDate    time.Time
}

type FolderFilters struct {
	Contacts        bool
	NonContacts     bool
	Groups          bool
	Broadcasts      bool
	Bots            bool
	ExcludeMuted    bool
	ExcludeRead     bool
	ExcludeArchived bool
	IncludePeers    []PeerKey
	ExcludePeers    []PeerKey
}

type Folder struct {
	ID       int
	Title    string
	Emoticon string
	Color    int
	HasColor bool
	Filters  FolderFilters
}

type CloudTheme struct {
	ID            int64
	Title         string
	Base          string
	Mode          string
	Accent        int
	MessageColors []int
	Wallpaper     MediaLocation
	HasWallpaper  bool
	Variants      []CloudThemeVariant
}

type CloudThemeVariant struct {
	Base          string
	Mode          string
	Accent        int
	MessageColors []int
	Wallpaper     MediaLocation
	HasWallpaper  bool
}

type Account struct {
	ID       int64
	Title    string
	Username string
	Active   bool
}

type Topic struct {
	ID          int
	Title       string
	IconColor   int
	IconEmojiID int64
	Closed      bool
	Pinned      bool
	Unread      int
	TopMessage  int
}
