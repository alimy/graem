package tg

import (
	"context"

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
