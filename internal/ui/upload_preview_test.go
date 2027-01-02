package appui

import (
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestUploadPreviewConfirmAndCancel(t *testing.T) {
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
	a.draft.Set("caption")
	a.openUploadPreview(alice, []string{"/tmp/a.png", "/tmp/b.pdf"}, false, "caption", 0, 0)
	if !a.uploadPreviewOpen.Peek() || len(a.uploadPreviewPaths) != 2 {
		t.Fatalf("preview open=%v paths=%v", a.uploadPreviewOpen.Peek(), a.uploadPreviewPaths)
	}
	if len(svc.files) != 0 {
		t.Fatalf("file sent before confirm: %v", svc.files)
	}
	a.confirmUploadPreview()
	if len(svc.files) != 2 || svc.uploadPeer != alice.Key || svc.uploadCaption != "caption" {
		t.Fatalf("files=%v peer=%q caption=%q", svc.files, svc.uploadPeer, svc.uploadCaption)
	}
	if a.uploadPreviewOpen.Peek() || a.draft.Peek() != "" {
		t.Fatalf("after send open=%v draft=%q", a.uploadPreviewOpen.Peek(), a.draft.Peek())
	}
	svc.files = nil
	a.openUploadPreview(alice, []string{"/tmp/c.mp4"}, false, "", 0, 0)
	a.closeUploadPreview()
	if len(svc.files) != 0 || a.uploadPreviewOpen.Peek() {
		t.Fatalf("cancel files=%v open=%v", svc.files, a.uploadPreviewOpen.Peek())
	}
}

func TestUploadPreviewEditableCaption(t *testing.T) {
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
	a.openUploadPreview(alice, []string{"/tmp/a.png"}, false, "old caption", 0, 0)
	a.uploadPreviewCaption.Set("new caption")
	a.confirmUploadPreview()
	if svc.uploadCaption != "new caption" {
		t.Fatalf("upload caption = %q", svc.uploadCaption)
	}
}

func TestUploadPreviewEditPhotoInFreeCrop(t *testing.T) {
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
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	dir := t.TempDir()
	path := filepath.Join(dir, "photo.png")
	if err := os.WriteFile(path, gradientPNG(t, 400, 300), 0o600); err != nil {
		t.Fatal(err)
	}
	a.openUploadPreview(alice, []string{path}, false, "", 0, 0)
	tt.Frame()
	if err := tt.Click("Edit"); err != nil {
		t.Fatalf("edit button: %v", err)
	}
	waitFor(t, func() bool {
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
		return !a.cropLoading.Peek() && a.cropBitmap.Peek() != nil
	})
	if !a.cropFree {
		t.Fatal("crop editor not in free mode")
	}
	a.applyCrop()
	waitFor(t, func() bool {
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
		return !a.cropOpen.Peek() && a.uploadPreviewPaths[0] != path
	})
	out := a.uploadPreviewPaths[0]
	if out == "" {
		t.Fatal("edited path empty")
	}
	defer os.Remove(out)
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 400 || img.Bounds().Dy() != 300 {
		t.Fatalf("free crop output size = %v", img.Bounds())
	}
}

func TestUploadPreviewSpoilerToggle(t *testing.T) {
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
	a.openUploadPreview(alice, []string{"/tmp/photo.png"}, false, "", 0, 0)
	if a.uploadPreviewSpoiler.Peek() {
		t.Fatal("spoiler enabled by default")
	}
	a.uploadPreviewSpoiler.Set(true)
	a.confirmUploadPreview()
	if !svc.uploadSpoiler {
		t.Fatal("spoiler media option was not sent")
	}
	a.openUploadPreview(alice, []string{"/tmp/song.mp3"}, true, "", 0, 0)
	if a.uploadPreviewSpoiler.Peek() {
		t.Fatal("spoiler should reset for audio uploads")
	}
	svc.uploadSpoiler = false
	a.uploadPreviewSpoiler.Set(true)
	a.confirmUploadPreview()
	if svc.uploadSpoiler {
		t.Fatal("audio upload sent spoiler flag")
	}
}
