package appui

import (
	"testing"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
)

func TestSendLocation(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.ready.Set(true)
	a.selected.Set(string(alice.Key))
	a.draft.Set("meet here")

	a.openLocation()
	if !a.locationOpen.Peek() || a.locationPeer != alice.Key {
		t.Fatalf("location dialog = %v %s", a.locationOpen.Peek(), a.locationPeer)
	}
	a.locationLat.Set("41.90278")
	a.locationLon.Set("12.49639")
	a.locationName.Set("Colosseum")
	a.locationAddress.Set("Piazza del Colosseo")
	a.sendLocation()
	if a.locationOpen.Peek() || a.locationErr.Peek() != "" {
		t.Fatalf("location close = %v %q", a.locationOpen.Peek(), a.locationErr.Peek())
	}
	if svc.locationPeer != alice.Key || svc.locationLat != 41.90278 || svc.locationLon != 12.49639 {
		t.Fatalf("sent location = %s %v %v", svc.locationPeer, svc.locationLat, svc.locationLon)
	}
	if svc.locationTitle != "Colosseum" || svc.locationAddress != "Piazza del Colosseo" || svc.locationCaption != "meet here" {
		t.Fatalf("location text = %q %q %q", svc.locationTitle, svc.locationAddress, svc.locationCaption)
	}
	if a.draft.Peek() != "" {
		t.Fatalf("draft left = %q", a.draft.Peek())
	}

	a.openLocation()
	a.locationLat.Set("120")
	a.locationLon.Set("12")
	a.sendLocation()
	if a.locationErr.Peek() == "" || !a.locationOpen.Peek() {
		t.Fatalf("invalid location accepted: %q %v", a.locationErr.Peek(), a.locationOpen.Peek())
	}
}

func TestSendContactPicker(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Phone: "+1 555 0100", IsContact: true}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob", Phone: "+1 555 0101", IsContact: true}
	carol := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Carol", Phone: "+1 555 0102"}
	target := &model.Peer{Key: model.UserKey(10), Kind: model.PeerUser, ID: 10, Title: "Target"}
	a := newTestApp(&cfg, svc, Hooks{})
	for _, peer := range []*model.Peer{alice, bob, carol, target} {
		a.reg.UpsertPeer(peer)
	}
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(target)}
	a.ready.Set(true)
	a.selected.Set(string(target.Key))

	a.openSendContact()
	if !a.contactSendOpen.Peek() || a.contactSendPeer != target.Key {
		t.Fatalf("contact picker = %v %s", a.contactSendOpen.Peek(), a.contactSendPeer)
	}
	contacts := a.sendableContacts()
	if len(contacts) != 2 || contacts[0].Key != alice.Key || contacts[1].Key != bob.Key {
		t.Fatalf("contacts = %v", contacts)
	}
	a.contactSendQuery.Set("bob")
	if contacts := a.sendableContacts(); len(contacts) != 1 || contacts[0].Key != bob.Key {
		t.Fatalf("filtered contacts = %v", contacts)
	}
	a.contactSendQuery.Set("")
	a.draft.Set("call me")
	a.sendContact(alice)
	if a.contactSendOpen.Peek() {
		t.Fatal("contact picker stayed open")
	}
	if svc.contactSendPeer != target.Key || svc.contactSendContact != alice.Key || svc.contactSendCaption != "call me" {
		t.Fatalf("sent contact = %s %s %q", svc.contactSendPeer, svc.contactSendContact, svc.contactSendCaption)
	}
	if a.draft.Peek() != "" {
		t.Fatalf("draft left = %q", a.draft.Peek())
	}
}
