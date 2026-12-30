package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestEmojiShortcodeSuggestions(t *testing.T) {
	start, suggestions, ok := emojiShortcodeSuggestions("hello :smi")
	if !ok || start != 6 {
		t.Fatalf("start=%d suggestions=%v ok=%v", start, suggestions, ok)
	}
	if suggestions[0].Code != "smile" || suggestions[0].Emoji != "😄" {
		t.Fatalf("suggestions = %+v", suggestions)
	}
	if _, _, ok := emojiShortcodeSuggestions("hello :zzz"); ok {
		t.Fatal("unknown prefix should not suggest")
	}
	if _, _, ok := emojiShortcodeSuggestions(":smile "); ok {
		t.Fatal("trailing space should close suggestions")
	}
	value, ok := autoReplaceEmojiToken("hi :)")
	if !ok || value != "hi 🙂" {
		t.Fatalf("auto replace = %q %v", value, ok)
	}
}

func TestEmojiSuggestApplyAndTab(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.ready.Set(true)
	a.selected.Set(string(alice.Key))
	a.draft.Set("hello :hear")
	a.emojiSuggestChanged("hello :hear")
	if !a.emojiSuggestOpen.Peek() || len(a.emojiSuggestions.Peek()) == 0 {
		t.Fatalf("suggest open=%v items=%+v", a.emojiSuggestOpen.Peek(), a.emojiSuggestions.Peek())
	}
	if !a.applyFirstEmojiSuggestion() {
		t.Fatal("apply first failed")
	}
	if a.draft.Peek() != "hello ❤️ " || a.emojiSuggestOpen.Peek() {
		t.Fatalf("draft=%q open=%v", a.draft.Peek(), a.emojiSuggestOpen.Peek())
	}
	a.draft.Set("hi :)")
	if !a.maybeAutoReplaceEmoji() || a.draft.Peek() != "hi 🙂" {
		t.Fatalf("auto replace draft=%q", a.draft.Peek())
	}
}
