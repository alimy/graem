package tg

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"time"

	"github.com/gotd/td/telegram/downloader"
	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func (c *Client) Download(ctx context.Context, loc model.MediaLocation) ([]byte, error) {
	return c.DownloadWithProgress(ctx, loc, nil)
}

func (c *Client) DownloadWithProgress(ctx context.Context, loc model.MediaLocation, progress downloader.ProgressFunc) ([]byte, error) {
	location, err := c.fileLocation(loc)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var buf bytes.Buffer
	var builder *downloader.Builder
	if c.telegram != nil {
		builder = c.telegram.Download(location)
	} else {
		builder = downloader.NewDownloader().Download(c.api, location)
	}
	builder = builder.WithThreads(2)
	if progress != nil {
		builder = builder.WithProgress(progress)
	}
	_, err = builder.Stream(ctx, &buf)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (c *Client) StreamMedia(ctx context.Context, loc model.MediaLocation, offset int64, w io.Writer) error {
	location, err := c.fileLocation(loc)
	if err != nil {
		return err
	}
	var builder *downloader.Builder
	if c.telegram != nil {
		builder = c.telegram.Download(location)
	} else {
		builder = downloader.NewDownloader().Download(c.api, location)
	}
	if offset > 0 {
		builder = builder.WithOffset(offset).WithVerify(true)
	}
	_, err = builder.WithThreads(2).Stream(ctx, w)
	return err
}

func (c *Client) fileLocation(loc model.MediaLocation) (tg.InputFileLocationClass, error) {
	var location tg.InputFileLocationClass
	switch loc.Kind {
	case model.LocationPhoto:
		if loc.PhotoID == 0 {
			return nil, fmt.Errorf("photo has no id")
		}
		location = &tg.InputPhotoFileLocation{
			ID:            loc.PhotoID,
			AccessHash:    loc.AccessHash,
			FileReference: loc.FileReference,
			ThumbSize:     loc.ThumbSize,
		}
	case model.LocationDocument:
		if loc.PhotoID == 0 {
			return nil, fmt.Errorf("document has no id")
		}
		location = &tg.InputDocumentFileLocation{
			ID:            loc.PhotoID,
			AccessHash:    loc.AccessHash,
			FileReference: loc.FileReference,
			ThumbSize:     loc.ThumbSize,
		}
	case model.LocationPeerPhoto:
		peer := c.cachedPeer(loc.Peer)
		if peer == nil {
			return nil, fmt.Errorf("unknown peer for photo")
		}
		input, err := inputPeer(peer)
		if err != nil {
			return nil, err
		}
		location = &tg.InputPeerPhotoFileLocation{
			Peer:    input,
			PhotoID: loc.PhotoID,
			Big:     loc.ThumbSize == "big",
		}
	default:
		return nil, fmt.Errorf("unknown media location")
	}
	return location, nil
}

func (c *Client) AvatarLocation(p *model.Peer) (model.MediaLocation, bool) {
	if p == nil || p.PhotoID == 0 {
		return model.MediaLocation{}, false
	}
	return model.MediaLocation{
		Kind:    model.LocationPeerPhoto,
		Peer:    p.Key,
		PhotoID: p.PhotoID,
		DCID:    p.PhotoDCID,
	}, true
}

func (c *Client) GetFullPeer(peer *model.Peer) {
	if peer == nil || !c.ready.Load() {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		var updated *model.Peer
		var extra []*model.Peer
		switch peer.Kind {
		case model.PeerUser:
			input, err := inputUser(peer)
			if err != nil {
				return
			}
			res, err := c.api.UsersGetFullUser(ctx, input)
			if err != nil {
				c.log.Zap.Debug("get full user", zapString("peer", string(peer.Key)), zapErr(err))
				return
			}
			full := res.FullUser
			cp := *peer
			cp.Bio = full.About
			note, _ := full.GetNote()
			cp.Note = note.Text
			if info, ok := full.GetBotInfo(); ok {
				cp.IsBot = true
				if cp.Bio == "" {
					cp.Bio = info.Description
				}
				cp.BotPrivacyURL = info.PrivacyPolicyURL
				commands := make([]model.BotCommand, 0, len(info.Commands))
				for _, cmd := range info.Commands {
					commands = append(commands, model.BotCommand{
						Command:     cmd.Command,
						Description: cmd.Description,
					})
				}
				cp.BotCommands = commands
				if menu, ok := info.GetMenuButton(); ok {
					switch button := menu.(type) {
					case *tg.BotMenuButton:
						cp.BotMenuText = button.Text
						cp.BotMenuURL = button.URL
					case *tg.BotMenuButtonCommands:
						cp.BotMenuCommands = true
					}
				}
			}
			if id, dc := photoInfo(full.ProfilePhoto); id != 0 {
				cp.PhotoID, cp.PhotoDCID = id, dc
			}
			updated = &cp
		case model.PeerChannel:
			input, err := inputChannel(peer)
			if err != nil {
				return
			}
			res, err := c.api.ChannelsGetFullChannel(ctx, input)
			if err != nil {
				c.log.Zap.Debug("get full channel", zapString("peer", string(peer.Key)), zapErr(err))
				return
			}
			if full, ok := res.FullChat.(*tg.ChannelFull); ok {
				cp := *peer
				cp.Bio = full.About
				if full.ParticipantsCount > 0 {
					cp.Members = full.ParticipantsCount
				}
				if full.SlowmodeSeconds > 0 {
					cp.SlowModeSeconds = full.SlowmodeSeconds
				}
				if full.LinkedChatID != 0 {
					cp.LinkedChatID = full.LinkedChatID
				}
				if id, dc := photoInfo(full.ChatPhoto); id != 0 {
					cp.PhotoID, cp.PhotoDCID = id, dc
				}
				perms := model.DefaultGroupPermissions()
				for _, raw := range res.Chats {
					chat, ok := raw.(*tg.Channel)
					if !ok || chat.ID != peer.ID {
						continue
					}
					cp.IsGroup = chat.Megagroup
					cp.IsChannel = chat.Broadcast
					cp.IsForum = chat.Forum
					cp.Left = chat.Left
					cp.IsDeleted = chat.Left
					if rights, ok := chat.GetDefaultBannedRights(); ok {
						perms = groupPermissionsFromRights(rights)
					}
					break
				}
				cp.WriteKnown = true
				applySelfChannelAccess(&cp, c.selfParticipant(ctx, input), perms)
				updated = &cp
			}
			for _, raw := range res.Chats {
				var linked *model.Peer
				switch chat := raw.(type) {
				case *tg.Channel:
					linked = peerFromChannel(chat)
				case *tg.Chat:
					linked = peerFromChat(chat)
				}
				if linked == nil {
					continue
				}
				c.rememberPeer(linked)
				extra = append(extra, linked)
			}
		case model.PeerChat:
			res, err := c.api.MessagesGetFullChat(ctx, peer.ID)
			if err != nil {
				c.log.Zap.Debug("get full chat", zapString("peer", string(peer.Key)), zapErr(err))
				return
			}
			if full, ok := res.FullChat.(*tg.ChatFull); ok {
				cp := *peer
				cp.Bio = full.About
				if id, dc := photoInfo(full.ChatPhoto); id != 0 {
					cp.PhotoID, cp.PhotoDCID = id, dc
				}
				perms := model.DefaultGroupPermissions()
				for _, raw := range res.Chats {
					chat, ok := raw.(*tg.Chat)
					if !ok || chat.ID != peer.ID {
						continue
					}
					if rights, ok := chat.GetDefaultBannedRights(); ok {
						perms = groupPermissionsFromRights(rights)
					}
					break
				}
				applySendPermissions(&cp, perms, tg.ChatBannedRights{})
				updated = &cp
			}
		}
		if updated == nil {
			return
		}
		c.rememberPeer(updated)
		if updated.Kind == model.PeerUser {
			c.handler.OnContactNote(updated.Key, updated.Note)
		}
		c.handler.OnPeers(append(extra, updated))
	}()
}

func (c *Client) selfParticipant(ctx context.Context, channel tg.InputChannelClass) tg.ChannelParticipantClass {
	self := c.self
	if self == nil {
		return nil
	}
	input, err := inputPeer(self)
	if err != nil {
		return nil
	}
	res, err := c.api.ChannelsGetParticipant(ctx, &tg.ChannelsGetParticipantRequest{
		Channel:     channel,
		Participant: input,
	})
	if err != nil || res == nil {
		return nil
	}
	return res.Participant
}

func applySelfChannelAccess(p *model.Peer, raw tg.ChannelParticipantClass, perms model.GroupPermissions) {
	if p == nil {
		return
	}
	p.WriteKnown = true
	if raw != nil {
		switch participant := raw.(type) {
		case *tg.ChannelParticipantCreator:
			p.IsCreator = true
			p.Left = false
			p.AdminRights = adminRightsFromTG(participant.AdminRights)
		case *tg.ChannelParticipantAdmin:
			p.IsAdmin = true
			p.Left = false
			p.AdminRights = adminRightsFromTG(participant.AdminRights)
		case *tg.ChannelParticipantBanned:
			if participant.Left {
				p.Left = true
			}
		case *tg.ChannelParticipantLeft:
			p.Left = true
		}
	}
	if p.IsChannel {
		if p.IsCreator || (p.IsAdmin && p.AdminRights.PostMessages) {
			p.CanPostMessages = true
			p.AllowTexts = true
			p.AllowMedia = true
			p.AllowStickers = true
			p.AllowGifs = true
			p.AllowInline = true
			p.AllowPolls = true
			return
		}
		p.CanPostMessages = false
		p.AllowTexts = false
		p.AllowMedia = false
		p.AllowStickers = false
		p.AllowGifs = false
		p.AllowInline = false
		p.AllowPolls = false
		return
	}
	if p.IsCreator || p.IsAdmin {
		p.AllowTexts = true
		p.AllowMedia = true
		p.AllowStickers = true
		p.AllowGifs = true
		p.AllowInline = true
		p.AllowPolls = true
		return
	}
	var banned tg.ChatBannedRights
	if participant, ok := raw.(*tg.ChannelParticipantBanned); ok {
		banned = participant.BannedRights
	}
	applySendPermissions(p, perms, banned)
	if p.Left {
		p.AllowTexts = false
		p.AllowMedia = false
		p.AllowStickers = false
		p.AllowGifs = false
		p.AllowInline = false
		p.AllowPolls = false
	}
}

func applySendPermissions(p *model.Peer, perms model.GroupPermissions, banned tg.ChatBannedRights) {
	p.WriteKnown = true
	p.AllowTexts = perms.SendMessages && !banned.SendMessages
	p.AllowMedia = perms.SendMedia && !banned.SendMedia
	p.AllowStickers = perms.SendStickers && !banned.SendStickers
	p.AllowGifs = perms.SendGifs && !banned.SendGifs
	p.AllowInline = perms.SendInline && !banned.SendInline
	p.AllowPolls = perms.SendPolls && !banned.SendPolls
}

func photoInfo(photo tg.PhotoClass) (id int64, dc int) {
	if p, ok := photo.(*tg.Photo); ok {
		return p.ID, p.DCID
	}
	return 0, 0
}
