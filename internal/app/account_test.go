package app

import (
	"os"
	"testing"

	"github.com/alimy/graem/internal/model"
)

func TestAccountMetadataRoundTrip(t *testing.T) {
	path := t.TempDir() + "/account.json"
	self := &model.Peer{Key: model.UserKey(42), Kind: model.PeerUser, ID: 42, Title: "Kin", Username: "kin"}
	if err := writeAccount(path, accountFromPeer(self)); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v", info.Mode().Perm())
	}
	meta, err := readAccount(path)
	if err != nil {
		t.Fatal(err)
	}
	if meta.UserID != 42 || meta.Title != "Kin" || meta.Username != "kin" {
		t.Fatalf("meta = %+v", meta)
	}
}

func TestCachedSelfFallsBackToAccountMetadata(t *testing.T) {
	meta := accountMeta{UserID: 7, Title: "Cached", Username: "cached"}
	self := cachedSelf(nil, meta)
	if self == nil || self.ID != 7 || !self.IsSelf || self.Key != model.UserKey(7) {
		t.Fatalf("self = %+v", self)
	}
	known := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, IsSelf: true}
	if got := cachedSelf([]*model.Peer{known}, meta); got != known {
		t.Fatalf("expected stored self peer")
	}
}
