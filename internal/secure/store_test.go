package secure

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestEncryptedSessionStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.json")
	data := []byte(`{"version":1,"data":{"auth_key":[1,2,3]}}`)
	store := New(path)
	if err := store.StoreSession(context.Background(), data); err != nil {
		t.Fatal(err)
	}
	if store.Encrypted() {
		t.Fatal("a plain session is encrypted")
	}
	if err := store.SetPasscode("", "secret"); err != nil {
		t.Fatal(err)
	}
	if !store.Encrypted() {
		t.Fatal("session is not encrypted")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) == string(data) {
		t.Fatal("session is stored in plain text")
	}
	locked := New(path)
	if _, err := locked.LoadSession(context.Background()); !errors.Is(err, ErrLocked) {
		t.Fatalf("locked load = %v", err)
	}
	if err := locked.Unlock("wrong"); !errors.Is(err, ErrWrongPasscode) {
		t.Fatalf("wrong passcode = %v", err)
	}
	if err := locked.Unlock("secret"); err != nil {
		t.Fatal(err)
	}
	got, err := locked.LoadSession(context.Background())
	if err != nil || string(got) != string(data) {
		t.Fatalf("unlocked load = %q %v", got, err)
	}
	updated := []byte(`{"version":1,"data":{"auth_key":[4,5,6]}}`)
	if err := locked.StoreSession(context.Background(), updated); err != nil {
		t.Fatal(err)
	}
	again := New(path)
	if err := again.Unlock("secret"); err != nil {
		t.Fatal(err)
	}
	got, err = again.LoadSession(context.Background())
	if err != nil || string(got) != string(updated) {
		t.Fatalf("updated load = %q %v", got, err)
	}
	if err := again.SetPasscode("secret", ""); err != nil {
		t.Fatal(err)
	}
	if again.Encrypted() {
		t.Fatal("passcode removal left the session encrypted")
	}
	plain := New(path)
	got, err = plain.LoadSession(context.Background())
	if err != nil || string(got) != string(updated) {
		t.Fatalf("plain load = %q %v", got, err)
	}
}

func TestCacheKeyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.key")
	key, err := LoadOrCreateCacheKey(path, nil)
	if err != nil || len(key) != cacheKeyLen {
		t.Fatalf("plain key = %v %v", key, err)
	}
	loaded, err := ReadCacheKey(path, nil)
	if err != nil || string(loaded) != string(key) {
		t.Fatalf("plain reload = %v %v", loaded, err)
	}
	protector := []byte("01234567890123456789012345678901")
	if err := WriteCacheKey(path, key, protector); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadCacheKey(path, nil); !errors.Is(err, ErrLocked) {
		t.Fatalf("protected key without master = %v", err)
	}
	loaded, err = ReadCacheKey(path, protector)
	if err != nil || string(loaded) != string(key) {
		t.Fatalf("protected reload = %v %v", loaded, err)
	}
}
