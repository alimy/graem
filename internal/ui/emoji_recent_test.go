package appui

import (
	"fmt"
	"testing"

	"github.com/alimy/graem/internal/config"
)

func TestRecentEmojisPersistAndCategory(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	cfg.RecentEmojis = []string{"🔥", "😀"}
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	if cats := a.currentEmojiCategories(); len(cats) == 0 || cats[0].key != "recent" || len(cats[0].emojis) != 2 {
		t.Fatalf("recent category = %+v", cats)
	}
	a.recordRecentEmoji("😀")
	if got := a.recentEmojis.Peek(); len(got) != 2 || got[0] != "😀" || got[1] != "🔥" {
		t.Fatalf("recent order = %v", got)
	}
	if len(cfg.RecentEmojis) != 2 || cfg.RecentEmojis[0] != "😀" || saved == 0 {
		t.Fatalf("recent cfg = %v saved=%d", cfg.RecentEmojis, saved)
	}
	for i := 0; i < 30; i++ {
		a.recordRecentEmoji(fmt.Sprintf("E%d", i))
	}
	if got := a.recentEmojis.Peek(); len(got) != 24 || got[0] != "E29" || got[23] != "E6" {
		t.Fatalf("recent cap = %v", got)
	}
}
