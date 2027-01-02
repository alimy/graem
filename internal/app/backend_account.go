package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/alimy/graem/internal/model"
)

func (a *App) CheckUsername(username string) (bool, error) {
	if c := a.tgClient(); c != nil {
		return c.CheckUsername(username)
	}
	return false, errors.New("telegram client is not ready")
}

func (a *App) LoadTwoStepState() (model.TwoStepState, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadTwoStepState()
	}
	return model.TwoStepState{}, errors.New("telegram client is not ready")
}

func (a *App) UpdateTwoStepPassword(current, next, hint string) error {
	if c := a.tgClient(); c != nil {
		return c.UpdateTwoStepPassword(current, next, hint)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) TranslateMessage(peer *model.Peer, msgID int, toLang string) (string, error) {
	if c := a.tgClient(); c != nil {
		return c.TranslateMessage(peer, msgID, toLang)
	}
	return "", errors.New("telegram client is not ready")
}

func (a *App) EditScheduled(peer *model.Peer, id int, text string, when time.Time, repeat int) {
	if c := a.tgClient(); c != nil {
		c.EditScheduled(peer, id, text, when, repeat)
	}
}

func (a *App) LoadScheduled(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.LoadScheduled(peer)
	}
}

func (a *App) DeleteScheduled(peer *model.Peer, ids []int) {
	if c := a.tgClient(); c != nil {
		c.DeleteScheduled(peer, ids)
	}
}

func (a *App) SendScheduledNow(peer *model.Peer, ids []int) {
	if c := a.tgClient(); c != nil {
		c.SendScheduledNow(peer, ids)
	}
}

func (a *App) SendFile(peer *model.Peer, path, caption string, replyTo, topicID int, spoiler bool) {
	if c := a.tgClient(); c != nil {
		c.SendFile(peer, path, caption, replyTo, topicID, spoiler)
	}
}

func (a *App) SendLocation(peer *model.Peer, lat, lon float64, title, address, caption string, replyTo, topicID int) {
	if c := a.tgClient(); c != nil {
		c.SendLocation(peer, lat, lon, title, address, caption, replyTo, topicID)
	}
}

func (a *App) SendContact(peer, contact *model.Peer, caption string, replyTo, topicID int) {
	if c := a.tgClient(); c != nil {
		c.SendContact(peer, contact, caption, replyTo, topicID)
	}
}

func (a *App) CreatePoll(peer *model.Peer, draft model.PollDraft, replyTo, topicID int) {
	if c := a.tgClient(); c != nil {
		c.CreatePoll(peer, draft, replyTo, topicID)
	}
}

func (a *App) ClosePoll(peer *model.Peer, msgID int, poll *model.Poll) {
	if c := a.tgClient(); c != nil {
		c.ClosePoll(peer, msgID, poll)
	}
}

func (a *App) CreateTodo(peer *model.Peer, draft model.TodoDraft, replyTo, topicID int) {
	if c := a.tgClient(); c != nil {
		c.CreateTodo(peer, draft, replyTo, topicID)
	}
}

func (a *App) ToggleTodo(peer *model.Peer, msgID int, ids []int, done bool) {
	if c := a.tgClient(); c != nil {
		c.ToggleTodo(peer, msgID, ids, done)
	}
}

func (a *App) SendReaction(peer *model.Peer, msgID int, emoji string, documentID int64) {
	if c := a.tgClient(); c != nil {
		c.SendReaction(peer, msgID, emoji, documentID)
	}
}

func (a *App) LoadReactionList(peer *model.Peer, msgID int) ([]model.ReactionUser, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadReactionList(peer, msgID)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) LoadCustomEmoji(ids []int64) ([]model.Sticker, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadCustomEmoji(ids)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) EditMessage(peer *model.Peer, id int, text string) {
	if c := a.tgClient(); c != nil {
		c.EditMessage(peer, id, text)
	}
}

func (a *App) UpdateProfile(first, last, bio string) {
	if c := a.tgClient(); c != nil {
		c.UpdateProfile(first, last, bio)
	}
}

func (a *App) UpdateUsername(username string) {
	if c := a.tgClient(); c != nil {
		c.UpdateUsername(username)
	}
}

func (a *App) EditPeerInfo(peer *model.Peer, title, about string) {
	if c := a.tgClient(); c != nil {
		c.EditPeerInfo(peer, title, about)
	}
}

func (a *App) UploadPeerPhoto(peer *model.Peer, path string) {
	if c := a.tgClient(); c != nil {
		c.UploadPeerPhoto(peer, path)
	}
}

func (a *App) ResolveUsername(username string, messageID int) {
	if c := a.tgClient(); c != nil {
		c.ResolveUsername(username, messageID)
	}
}

func (a *App) RefreshMessages(peer *model.Peer, ids []int) {
	if c := a.tgClient(); c != nil {
		c.RefreshMessages(peer, ids)
	}
}

func (a *App) LoadMembers(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.LoadMembers(peer)
	}
}

func (a *App) LoadJoinRequests(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.LoadJoinRequests(peer)
	}
}

func (a *App) ResolveJoinRequest(peer, user *model.Peer, approve bool) {
	if c := a.tgClient(); c != nil {
		c.ResolveJoinRequest(peer, user, approve)
	}
}

func (a *App) RemoveMember(peer, member *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.RemoveMember(peer, member)
	}
}

func (a *App) PromoteMember(peer, member *model.Peer, rights model.AdminRights, rank string) {
	if c := a.tgClient(); c != nil {
		c.PromoteMember(peer, member, rights, rank)
	}
}

func (a *App) DemoteMember(peer, member *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.DemoteMember(peer, member)
	}
}

func (a *App) UploadProfilePhoto(path string) {
	if c := a.tgClient(); c != nil {
		c.UploadProfilePhoto(path)
	}
}

func (a *App) AddContact(phone, first, last string) {
	if c := a.tgClient(); c != nil {
		c.AddContact(phone, first, last)
	}
}

func (a *App) SaveContact(peer *model.Peer, phone, first, last, note string) {
	if c := a.tgClient(); c != nil {
		c.SaveContact(peer, phone, first, last, note)
	}
}

func (a *App) ReportPeer(peer *model.Peer) error {
	if c := a.tgClient(); c != nil {
		return c.ReportPeer(peer)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) DeleteContact(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.DeleteContact(peer)
	}
}

func (a *App) ForwardMessages(to, from *model.Peer, ids []int, opts model.ForwardOptions) {
	if c := a.tgClient(); c != nil {
		c.ForwardMessages(to, from, ids, opts)
	}
}

func (a *App) DeleteMessages(peer *model.Peer, ids []int) {
	if c := a.tgClient(); c != nil {
		c.DeleteMessages(peer, ids)
	}
}

func (a *App) PinMessage(peer *model.Peer, id int, unpin bool) {
	if c := a.tgClient(); c != nil {
		c.PinMessage(peer, id, unpin)
	}
}

func (a *App) VotePoll(peer *model.Peer, msgID int, options [][]byte) {
	if c := a.tgClient(); c != nil {
		c.VotePoll(peer, msgID, options)
	}
}

func (a *App) LoadPollVotes(peer *model.Peer, msgID int, option []byte) ([]model.PollVoter, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadPollVotes(peer, msgID, option)
	}
	return nil, errors.New("poll votes are unavailable")
}

func (a *App) ReadReactions(peer *model.Peer, topicID int) {
	if c := a.tgClient(); c != nil {
		c.ReadReactions(peer, topicID)
	}
}

func (a *App) ReadHistory(peer *model.Peer, maxID int) {
	if c := a.tgClient(); c != nil {
		c.ReadHistory(peer, maxID)
	}
}

func (a *App) MarkDialogUnread(peer *model.Peer, unread bool) {
	if c := a.tgClient(); c != nil {
		c.MarkDialogUnread(peer, unread)
	}
}

func (a *App) SetTyping(peer *model.Peer, topicID int) {
	if c := a.tgClient(); c != nil {
		c.SetTyping(peer, topicID)
	}
}

func (a *App) SetNotifySettings(peer *model.Peer, settings model.NotifySettings) {
	if c := a.tgClient(); c != nil {
		c.SetNotifySettings(peer, settings)
	}
}

func (a *App) PinDialog(peer *model.Peer, pinned bool) {
	if c := a.tgClient(); c != nil {
		c.PinDialog(peer, pinned)
	}
}

func (a *App) SetArchived(peer *model.Peer, archived bool) {
	if c := a.tgClient(); c != nil {
		c.SetArchived(peer, archived)
	}
}

func (a *App) DeleteChat(peer *model.Peer, clear bool) {
	if c := a.tgClient(); c != nil {
		c.DeleteChat(peer, clear)
	}
}

func (a *App) ClearHistory(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.ClearHistory(peer)
	}
}

func (a *App) LoadSharedMedia(peer *model.Peer, filter model.SearchFilter, offsetID int) ([]*model.Message, bool, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadSharedMedia(peer, filter, offsetID)
	}
	return nil, true, errors.New("telegram client is not ready")
}

func (a *App) GetFullPeer(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.GetFullPeer(peer)
	}
}

func (a *App) StreamMedia(ctx context.Context, loc model.MediaLocation, offset int64, w io.Writer) error {
	if c := a.tgClient(); c != nil {
		return c.StreamMedia(ctx, loc, offset, w)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) Download(ctx context.Context, loc model.MediaLocation) ([]byte, error) {
	if c := a.tgClient(); c != nil {
		return c.Download(ctx, loc)
	}
	return nil, fmt.Errorf("Telegram is not connected")
}

func (a *App) ExportHistory(peer *model.Peer, since time.Time) ([]*model.Message, []*model.Peer, error) {
	if c := a.tgClient(); c != nil {
		return c.ExportHistory(peer, since)
	}
	return nil, nil, errors.New("telegram client is not ready")
}

func (a *App) InlineQuery(peer *model.Peer, username, query string) (*model.InlineResults, error) {
	if c := a.tgClient(); c != nil {
		return c.InlineQuery(peer, username, query)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) InlineQueryPage(peer *model.Peer, username, query, offset string) (*model.InlineResults, error) {
	if c := a.tgClient(); c != nil {
		return c.InlineQueryPage(peer, username, query, offset)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) SendInlineResult(peer *model.Peer, queryID int64, resultID string, replyTo, topicID int) int64 {
	if c := a.tgClient(); c != nil {
		return c.SendInlineResult(peer, queryID, resultID, replyTo, topicID)
	}
	return 0
}

func (a *App) LoadStickerSets() ([]model.StickerSet, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadStickerSets()
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) LoadStickerSet(set model.StickerSet) ([]model.Sticker, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadStickerSet(set)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) SearchStickers(query string) ([]model.Sticker, error) {
	if c := a.tgClient(); c != nil {
		return c.SearchStickers(query)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) SearchStickersPage(query string, offset int) ([]model.Sticker, int, error) {
	if c := a.tgClient(); c != nil {
		return c.SearchStickersPage(query, offset)
	}
	return nil, 0, errors.New("telegram client is not ready")
}

func (a *App) SendSticker(peer *model.Peer, sticker model.Sticker, replyTo, topicID int) int64 {
	if c := a.tgClient(); c != nil {
		return c.SendSticker(peer, sticker, replyTo, topicID)
	}
	return 0
}

func (a *App) LoadSavedGifs() ([]model.Sticker, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadSavedGifs()
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) SendGif(peer *model.Peer, gif model.Sticker, replyTo, topicID int) int64 {
	if c := a.tgClient(); c != nil {
		return c.SendGif(peer, gif, replyTo, topicID)
	}
	return 0
}

func (a *App) RemoveSavedGif(gif model.Sticker) error {
	if c := a.tgClient(); c != nil {
		return c.RemoveSavedGif(gif)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) ReorderStickerSets(ids []int64) error {
	if c := a.tgClient(); c != nil {
		return c.ReorderStickerSets(ids)
	}
	return nil
}

func (a *App) UninstallStickerSet(set model.StickerSet) error {
	if c := a.tgClient(); c != nil {
		return c.UninstallStickerSet(set)
	}
	return errors.New("telegram client is not ready")
}
