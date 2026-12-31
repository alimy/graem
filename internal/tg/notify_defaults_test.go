package tg

import (
	"testing"

	"github.com/gotd/td/tg"
)

func TestNotifyInputForKind(t *testing.T) {
	if _, ok := notifyInputForKind("users").(*tg.InputNotifyUsers); !ok {
		t.Fatal("users input")
	}
	if _, ok := notifyInputForKind("groups").(*tg.InputNotifyChats); !ok {
		t.Fatal("groups input")
	}
	if _, ok := notifyInputForKind("channels").(*tg.InputNotifyBroadcasts); !ok {
		t.Fatal("channels input")
	}
}
