package tg

import (
	"context"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) loadContacts(ctx context.Context) {
	res, err := c.api.ContactsGetContacts(ctx, 0)
	if err != nil {
		c.log.Zap.Debug("load contacts", zapErr(err))
		return
	}
	var (
		users    []tg.UserClass
		contacts []tg.Contact
	)
	switch v := res.(type) {
	case *tg.ContactsContacts:
		users, contacts = v.Users, v.Contacts
	case *tg.ContactsContactsNotModified:
		return
	default:
		return
	}
	mutual := make(map[int64]bool, len(contacts))
	for _, contact := range contacts {
		mutual[contact.UserID] = contact.Mutual
	}
	es := newEntitySet(0)
	for _, u := range users {
		if user, ok := u.(*tg.User); ok {
			es.users[user.ID] = user
		}
	}
	peers := make([]*model.Peer, 0)
	for _, u := range es.users {
		p := peerFromUser(u)
		if p == nil {
			continue
		}
		p.IsContact = true
		p.MutualContact = mutual[u.ID]
		c.rememberPeer(p)
		peers = append(peers, p)
	}
	if len(peers) == 0 {
		return
	}
	c.handler.OnPeers(peers)
	c.handler.OnContacts(peers)
}

func (c *Client) AddContact(phone, first, last string) {
	phone = strings.TrimSpace(phone)
	first = strings.TrimSpace(first)
	if phone == "" || first == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		res, err := c.api.ContactsImportContacts(ctx, []tg.InputPhoneContact{{
			ClientID:  randomID(),
			Phone:     phone,
			FirstName: first,
			LastName:  strings.TrimSpace(last),
		}})
		if err != nil {
			c.log.Zap.Warn("add contact", zapErr(err))
			c.handler.OnContactFailed(err)
			return
		}
		imported := make(map[int64]bool, len(res.Imported))
		for _, contact := range res.Imported {
			imported[contact.UserID] = true
		}
		es := newEntitySet(0).absorb(res.Users)
		peers := make([]*model.Peer, 0, len(es.users))
		for _, u := range es.users {
			if !imported[u.ID] {
				continue
			}
			p := peerFromUser(u)
			if p == nil {
				continue
			}
			p.IsContact = true
			c.rememberPeer(p)
			peers = append(peers, p)
		}
		if len(peers) == 0 {
			c.handler.OnContactFailed(errString("the phone number is not on Telegram"))
			return
		}
		c.handler.OnPeers(peers)
		for _, p := range peers {
			c.handler.OnContact(p.Key, true)
		}
	}()
}

func (c *Client) SaveContact(peer *model.Peer, phone, first, last, note string) {
	if peer == nil || peer.Kind != model.PeerUser {
		return
	}
	first = strings.TrimSpace(first)
	if first == "" {
		return
	}
	note = strings.TrimSpace(note)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		input, err := inputUser(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		req := &tg.ContactsAddContactRequest{
			ID:        input,
			FirstName: first,
			LastName:  strings.TrimSpace(last),
			Phone:     strings.TrimSpace(phone),
		}
		req.SetNote(tg.TextWithEntities{Text: note})
		res, err := c.api.ContactsAddContact(ctx, req)
		if err != nil {
			c.log.Zap.Warn("save contact", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnContactFailed(err)
			return
		}
		c.consumeUpdates(res)
		updated := *peer
		updated.FirstName = first
		updated.LastName = strings.TrimSpace(last)
		updated.Title = strings.TrimSpace(first + " " + updated.LastName)
		if phone = strings.TrimSpace(phone); phone != "" {
			updated.Phone = phone
		}
		updated.Note = note
		updated.IsContact = true
		c.rememberPeer(&updated)
		c.handler.OnPeers([]*model.Peer{&updated})
		c.handler.OnContactNote(peer.Key, note)
	}()
}

func (c *Client) DeleteContact(peer *model.Peer) {
	if peer == nil || peer.Kind != model.PeerUser {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		input, err := inputUser(peer)
		if err != nil {
			c.handler.OnError(err)
			return
		}
		res, err := c.api.ContactsDeleteContacts(ctx, []tg.InputUserClass{input})
		if err != nil {
			c.log.Zap.Warn("delete contact", zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.consumeUpdates(res)
		c.handler.OnContact(peer.Key, false)
	}()
}

func (c *Client) ReportPeer(peer *model.Peer) error {
	if !c.ready.Load() || peer == nil || peer.IsSelf {
		return errString("report is unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ok, err := c.api.AccountReportPeer(ctx, &tg.AccountReportPeerRequest{
		Peer:   input,
		Reason: &tg.InputReportReasonSpam{},
	})
	if err != nil {
		return err
	}
	if !ok {
		return errString("report was not accepted")
	}
	return nil
}

func (c *Client) BlockPeer(peer *model.Peer, blocked bool) {
	if !c.ready.Load() || peer == nil || peer.IsSelf {
		return
	}
	input, err := inputPeer(peer)
	if err != nil {
		c.handler.OnError(err)
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if blocked {
			_, err = c.api.ContactsBlock(ctx, &tg.ContactsBlockRequest{ID: input})
		} else {
			_, err = c.api.ContactsUnblock(ctx, &tg.ContactsUnblockRequest{ID: input})
		}
		if err != nil {
			c.log.Zap.Warn("block peer", zapBool("blocked", blocked), zapString("peer", string(peer.Key)), zapErr(err))
			c.handler.OnError(err)
			return
		}
		c.handler.OnPeerBlocked(peer.Key, blocked)
	}()
}

func (c *Client) LoadBlockedPeers() {
	if !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		res, err := c.api.ContactsGetBlocked(ctx, &tg.ContactsGetBlockedRequest{Limit: 100})
		if err != nil {
			c.log.Zap.Debug("get blocked peers", zapErr(err))
			return
		}
		var blocked []tg.PeerBlocked
		var chats []tg.ChatClass
		var users []tg.UserClass
		switch v := res.(type) {
		case *tg.ContactsBlocked:
			blocked, chats, users = v.Blocked, v.Chats, v.Users
		case *tg.ContactsBlockedSlice:
			blocked, chats, users = v.Blocked, v.Chats, v.Users
		default:
			return
		}
		entities := newEntitySet(0).absorb(users, chats)
		peers := make([]*model.Peer, 0, len(blocked))
		for _, item := range blocked {
			var peer *model.Peer
			switch id := item.PeerID.(type) {
			case *tg.PeerUser:
				if user := entities.users[id.UserID]; user != nil {
					peer = peerFromUser(user)
				}
			case *tg.PeerChat:
				if chat := entities.chats[id.ChatID]; chat != nil {
					peer = peerFromChat(chat)
				}
			case *tg.PeerChannel:
				if channel := entities.channels[id.ChannelID]; channel != nil {
					peer = peerFromChannel(channel)
				}
			}
			if peer == nil {
				continue
			}
			peer.Blocked = true
			c.rememberPeer(peer)
			peers = append(peers, peer)
		}
		if len(peers) > 0 {
			c.handler.OnPeers(peers)
		}
	}()
}

func (c *Client) SetCloseFriends(ids []int64) error {
	if !c.ready.Load() {
		return errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err := c.api.ContactsEditCloseFriends(ctx, ids)
	return err
}
