package tg

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/gotd/td/telegram/calls"
	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

type callRuntime struct {
	client   *calls.Client
	mu       sync.Mutex
	incoming *calls.IncomingCall
	peer     *model.Peer
	video    bool
	input    tg.InputPhoneCall
}

func (c *Client) setupCalls(d *tg.UpdateDispatcher) {
	if c.api == nil || d == nil {
		return
	}
	client := calls.NewClient(c.api, calls.Options{Logger: c.log.Gotd("gotd.calls")})
	rt := &callRuntime{client: client}
	client.OnIncoming(func(in *calls.IncomingCall) {
		peer := c.peerRef(model.UserKey(in.UserID()), newEntitySet(0))
		rt.mu.Lock()
		rt.incoming = in
		rt.peer = peer
		rt.video = in.Video()
		rt.mu.Unlock()
		c.handler.OnIncomingCall(peer, in.Video())
	})
	client.Register(*d)
	d.OnPhoneCall(func(ctx context.Context, entities tg.Entities, u *tg.UpdatePhoneCall) error {
		rt.mu.Lock()
		switch p := u.PhoneCall.(type) {
		case *tg.PhoneCallRequested:
			rt.input = tg.InputPhoneCall{ID: p.ID, AccessHash: p.AccessHash}
		case *tg.PhoneCallAccepted:
			rt.input = tg.InputPhoneCall{ID: p.ID, AccessHash: p.AccessHash}
		case *tg.PhoneCall:
			rt.input = tg.InputPhoneCall{ID: p.ID, AccessHash: p.AccessHash}
		case *tg.PhoneCallWaiting:
			rt.input = tg.InputPhoneCall{ID: p.ID, AccessHash: p.AccessHash}
		}
		rt.mu.Unlock()
		return client.Handle(ctx, u)
	})
	c.calls = rt
}

func (c *Client) StartCall(peer *model.Peer) {
	if peer == nil || peer.Kind != model.PeerUser || peer.IsSelf {
		return
	}
	if !c.ready.Load() || c.calls == nil {
		c.handler.OnCallState(peer, model.CallEnded, errString("calls are unavailable"))
		return
	}
	user, err := inputUser(peer)
	if err != nil {
		c.handler.OnCallState(peer, model.CallEnded, err)
		return
	}
	c.handler.OnCallState(peer, model.CallCalling, nil)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		conn, err := c.calls.client.Request(ctx, user)
		if err != nil {
			c.handler.OnCallState(peer, model.CallEnded, err)
			return
		}
		c.handler.OnCallState(peer, model.CallConnected, nil)
		conn.OnDisconnected(func() {
			c.handler.OnCallState(peer, model.CallEnded, nil)
		})
	}()
}

func (c *Client) AcceptCall() {
	if c.calls == nil {
		return
	}
	c.calls.mu.Lock()
	incoming := c.calls.incoming
	peer := c.calls.peer
	c.calls.incoming = nil
	c.calls.mu.Unlock()
	if incoming == nil {
		return
	}
	if peer != nil {
		c.handler.OnCallState(peer, model.CallConnecting, nil)
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		conn, err := incoming.Accept(ctx)
		if err != nil {
			if peer != nil {
				c.handler.OnCallState(peer, model.CallEnded, err)
			}
			return
		}
		if peer != nil {
			c.handler.OnCallState(peer, model.CallConnected, nil)
		}
		conn.OnDisconnected(func() {
			if peer != nil {
				c.handler.OnCallState(peer, model.CallEnded, nil)
			}
		})
	}()
}

func (c *Client) RejectCall() {
	if c.calls == nil {
		return
	}
	c.calls.mu.Lock()
	incoming := c.calls.incoming
	peer := c.calls.peer
	c.calls.incoming = nil
	c.calls.mu.Unlock()
	if incoming == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = incoming.Reject(ctx)
	if peer != nil {
		c.handler.OnCallState(peer, model.CallEnded, nil)
	}
}

func (c *Client) EndCall() {
	if c.calls == nil || c.calls.client == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = c.calls.client.Discard(ctx, calls.DiscardHangup)
}

func (c *Client) SetCallRating(peer *model.Peer, rating int, comment string) error {
	if c.calls == nil {
		return errString("calls are unavailable")
	}
	if rating < 1 {
		rating = 1
	} else if rating > 5 {
		rating = 5
	}
	comment = strings.TrimSpace(comment)
	if len(comment) > 512 {
		comment = comment[:512]
	}
	c.calls.mu.Lock()
	input := c.calls.input
	c.calls.mu.Unlock()
	if input.ID == 0 {
		return errString("no call to rate")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_, err := c.api.PhoneSetCallRating(ctx, &tg.PhoneSetCallRatingRequest{
		UserInitiative: true,
		Peer:           input,
		Rating:         rating,
		Comment:        comment,
	})
	if err == nil {
		c.calls.mu.Lock()
		c.calls.input = tg.InputPhoneCall{}
		c.calls.mu.Unlock()
	}
	return err
}
