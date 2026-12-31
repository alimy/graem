package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
)

func TestRecentReactions(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	cfg.RecentReactions = []string{"🔥", "❤️"}
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	choices := a.reactionEmojiChoices()
	if len(choices) < 2 || choices[0] != "🔥" || choices[1] != "❤️" {
		t.Fatalf("choices = %v", choices)
	}
	seen := map[string]int{}
	for _, emoji := range choices {
		seen[emoji]++
		if seen[emoji] > 1 {
			t.Fatalf("duplicate emoji %q in %v", emoji, choices)
		}
	}
	a.recordRecentReaction("❤️")
	if got := a.recentReactions.Peek(); len(got) != 2 || got[0] != "❤️" || got[1] != "🔥" {
		t.Fatalf("recent = %v", got)
	}
	if cfg.RecentReactions[0] != "❤️" || saved == 0 {
		t.Fatalf("cfg = %v saved=%d", cfg.RecentReactions, saved)
	}
	for i := 0; i < 20; i++ {
		a.recordRecentReaction(string(rune('A' + i)))
	}
	if got := a.recentReactions.Peek(); len(got) != 12 || got[0] != "T" {
		t.Fatalf("cap = %v", got)
	}
}
