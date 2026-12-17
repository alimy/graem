package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestAutoDownloadPolicy(t *testing.T) {
	cfg := config.Default()
	saved := 0
	a := newTestApp(&cfg, &fakeService{}, Hooks{SaveConfig: func() error {
		saved++
		return nil
	}})
	user := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7}
	group := &model.Peer{Key: model.ChatKey(8), Kind: model.PeerChat, ID: 8, IsGroup: true}
	channel := &model.Peer{Key: model.ChannelKey(9), Kind: model.PeerChannel, ID: 9, IsChannel: true}

	if !a.autoDownloadAllowed(user, model.Media{Kind: model.MediaPhoto}) {
		t.Fatal("default photos are not auto-downloaded")
	}
	if a.autoDownloadAllowed(user, model.Media{Kind: model.MediaVideo, Size: 1 << 20}) {
		t.Fatal("videos auto-download by default")
	}

	a.autoVideos.Set(true)
	if !a.autoDownloadAllowed(user, model.Media{Kind: model.MediaVideo, Size: 5 << 20}) {
		t.Fatal("video under the size limit denied")
	}
	if a.autoDownloadAllowed(user, model.Media{Kind: model.MediaVideo, Size: 20 << 20}) {
		t.Fatal("video over the size limit allowed")
	}
	a.autoGroups.Set(false)
	if a.autoDownloadAllowed(group, model.Media{Kind: model.MediaVideo, Size: 1 << 20}) {
		t.Fatal("video in a group allowed with groups off")
	}
	a.autoGroups.Set(true)
	if !a.autoDownloadAllowed(group, model.Media{Kind: model.MediaVideo, Size: 1 << 20}) {
		t.Fatal("video in a group denied")
	}
	if !a.autoDownloadAllowed(channel, model.Media{Kind: model.MediaVideo, Size: 1 << 20}) {
		t.Fatal("video in a channel denied")
	}

	a.metered.Store(true)
	if a.autoDownloadAllowed(user, model.Media{Kind: model.MediaPhoto}) {
		t.Fatal("photo auto-downloaded on a metered connection")
	}
	a.autoMetered.Set(true)
	if !a.autoDownloadAllowed(user, model.Media{Kind: model.MediaPhoto}) {
		t.Fatal("photo denied on a metered connection")
	}

	a.autoMaxMB.Set(0)
	if !a.autoDownloadAllowed(user, model.Media{Kind: model.MediaVideo, Size: 900 << 20}) {
		t.Fatal("no-limit size denied")
	}
	a.saveAutoDownload()
	if saved != 1 || cfg.AutoDownloadMaxMB != 0 || !cfg.AutoDownloadVideos || !cfg.AutoDownloadMetered {
		t.Fatalf("saved config = %d %+v", saved, cfg)
	}
}
