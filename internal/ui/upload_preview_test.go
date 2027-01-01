package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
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
