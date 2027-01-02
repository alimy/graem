package app

import (
	"errors"
	"time"

	"github.com/alimy/graem/internal/model"
)

func (a *App) SendAudio(peer *model.Peer, path, caption string, replyTo, topicID int) {
	if c := a.tgClient(); c != nil {
		c.SendAudio(peer, path, caption, replyTo, topicID)
	}
}

func (a *App) SendTextStyled(peer *model.Peer, text string, entities []model.Entity, replyTo, topicID int, silent bool, effect int64) int64 {
	if c := a.tgClient(); c != nil {
		return c.SendTextStyled(peer, text, entities, replyTo, topicID, silent, effect)
	}
	return 0
}

func (a *App) LoadChannelStats(peer *model.Peer) (*model.ChannelStats, []*model.Peer, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadChannelStats(peer)
	}
	return nil, nil, nil
}

func (a *App) TransferChatOwner(peer, member *model.Peer, password string) error {
	if c := a.tgClient(); c != nil {
		return c.TransferChatOwner(peer, member, password)
	}
	return nil
}

func (a *App) LoadAvailableEffects() ([]model.MessageEffect, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadAvailableEffects()
	}
	return nil, nil
}

func (a *App) SendTextSilent(peer *model.Peer, text string, replyTo, topicID int) int64 {
	if c := a.tgClient(); c != nil {
		return c.SendTextSilent(peer, text, replyTo, topicID)
	}
	return 0
}

func (a *App) SendTextScheduled(peer *model.Peer, text string, when time.Time, replyTo, topicID, repeat int) int64 {
	if c := a.tgClient(); c != nil {
		return c.SendTextScheduled(peer, text, when, replyTo, topicID, repeat)
	}
	return 0
}

func (a *App) ReplaceScheduledMedia(peer *model.Peer, id int, path, caption string, when time.Time, repeat int) {
	if c := a.tgClient(); c != nil {
		c.ReplaceScheduledMedia(peer, id, path, caption, when, repeat)
	}
}

func (a *App) LoadPrivacy() ([]model.PrivacySetting, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadPrivacy()
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) SetPrivacy(key, value string, allow, disallow []model.PrivacyUser) error {
	if c := a.tgClient(); c != nil {
		return c.SetPrivacy(key, value, allow, disallow)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) LoadAuthorizations() ([]model.Authorization, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadAuthorizations()
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) TerminateAuthorization(hash int64) error {
	if c := a.tgClient(); c != nil {
		return c.TerminateAuthorization(hash)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) TerminateOtherAuthorizations() error {
	if c := a.tgClient(); c != nil {
		return c.TerminateOtherAuthorizations()
	}
	return errors.New("telegram client is not ready")
}

func (a *App) LoadPeerPreview(peer *model.Peer) (*model.PeerPreview, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadPeerPreview(peer)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) LoadStory(peer *model.Peer, storyID int) (*model.Message, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadStory(peer, storyID)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) PayMessage(peer *model.Peer, msgID int) error {
	if c := a.tgClient(); c != nil {
		return c.PayMessage(peer, msgID)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) LoadAvailableReactions() ([]string, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadAvailableReactions()
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) StartCall(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.StartCall(peer)
	}
}

func (a *App) AcceptCall() {
	if c := a.tgClient(); c != nil {
		c.AcceptCall()
	}
}

func (a *App) RejectCall() {
	if c := a.tgClient(); c != nil {
		c.RejectCall()
	}
}

func (a *App) EndCall() {
	if c := a.tgClient(); c != nil {
		c.EndCall()
	}
}

func (a *App) SetCallRating(peer *model.Peer, rating int, comment string) error {
	if c := a.tgClient(); c != nil {
		return c.SetCallRating(peer, rating, comment)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) LoadStoriesArchive(peer *model.Peer, offsetID, limit int) ([]*model.Message, bool, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadStoriesArchive(peer, offsetID, limit)
	}
	return nil, true, errors.New("telegram client is not ready")
}

func (a *App) DeleteStories(peer *model.Peer, ids []int) error {
	if c := a.tgClient(); c != nil {
		return c.DeleteStories(peer, ids)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) LoadPeerStories(peer *model.Peer) ([]*model.Message, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadPeerStories(peer)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) LoadAdminLog(peer *model.Peer, query string) ([]model.AdminLogEvent, []*model.Peer, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadAdminLog(peer, query)
	}
	return nil, nil, errors.New("telegram client is not ready")
}

func (a *App) LoadGroupSettings(peer *model.Peer) (model.GroupPermissions, int, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadGroupSettings(peer)
	}
	return model.DefaultGroupPermissions(), 0, errors.New("telegram client is not ready")
}

func (a *App) SaveGroupPermissions(peer *model.Peer, perms model.GroupPermissions) error {
	if c := a.tgClient(); c != nil {
		return c.SaveGroupPermissions(peer, perms)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) SetSlowMode(peer *model.Peer, seconds int) error {
	if c := a.tgClient(); c != nil {
		return c.SetSlowMode(peer, seconds)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) LoadDefaultHistoryTTL() (int, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadDefaultHistoryTTL()
	}
	return 0, errors.New("telegram client is not ready")
}

func (a *App) SetDefaultHistoryTTL(period int) error {
	if c := a.tgClient(); c != nil {
		return c.SetDefaultHistoryTTL(period)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) LoadBusinessLinks() ([]model.BusinessLink, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadBusinessLinks()
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) CreateBusinessLink(message, title string) (model.BusinessLink, error) {
	if c := a.tgClient(); c != nil {
		return c.CreateBusinessLink(message, title)
	}
	return model.BusinessLink{}, errors.New("telegram client is not ready")
}

func (a *App) DeleteBusinessLink(link string) error {
	if c := a.tgClient(); c != nil {
		return c.DeleteBusinessLink(link)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) PressBotButton(peer *model.Peer, msgID int, data []byte) (string, string, error) {
	if c := a.tgClient(); c != nil {
		return c.PressBotButton(peer, msgID, data)
	}
	return "", "", errors.New("telegram client is not ready")
}

func (a *App) LoadStars() (model.StarsState, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadStars()
	}
	return model.StarsState{}, errors.New("telegram client is not ready")
}

func (a *App) ReadStory(peer *model.Peer, storyID int) error {
	if c := a.tgClient(); c != nil {
		return c.ReadStory(peer, storyID)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) ToggleStoryPinned(peer *model.Peer, storyID int, pinned bool) error {
	if c := a.tgClient(); c != nil {
		return c.ToggleStoryPinned(peer, storyID, pinned)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) SendStoryReaction(peer *model.Peer, storyID int, emoji string) error {
	if c := a.tgClient(); c != nil {
		return c.SendStoryReaction(peer, storyID, emoji)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) DeletePasskey(id string) error {
	if c := a.tgClient(); c != nil {
		return c.DeletePasskey(id)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) JoinPeer(peer *model.Peer) error {
	if c := a.tgClient(); c != nil {
		return c.JoinPeer(peer)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) CheckInvite(hash string) (*model.PeerPreview, error) {
	if c := a.tgClient(); c != nil {
		return c.CheckInvite(hash)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) JoinInvite(hash string) (*model.Peer, error) {
	if c := a.tgClient(); c != nil {
		return c.JoinInvite(hash)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) ExportInviteLink(peer *model.Peer) (string, error) {
	if c := a.tgClient(); c != nil {
		return c.ExportInviteLink(peer)
	}
	return "", errors.New("telegram client is not ready")
}

func (a *App) LoadInviteLinks(peer *model.Peer, allAdmins bool) ([]model.ExportedInvite, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadInviteLinks(peer, allAdmins)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) CreateInviteLink(peer *model.Peer, title string, usageLimit int, expireDate time.Time, requestNeeded bool) (model.ExportedInvite, error) {
	if c := a.tgClient(); c != nil {
		return c.CreateInviteLink(peer, title, usageLimit, expireDate, requestNeeded)
	}
	return model.ExportedInvite{}, errors.New("telegram client is not ready")
}

func (a *App) EditInviteLink(peer *model.Peer, link, title string, usageLimit int, revoke bool) (model.ExportedInvite, error) {
	if c := a.tgClient(); c != nil {
		return c.EditInviteLink(peer, link, title, usageLimit, revoke)
	}
	return model.ExportedInvite{}, errors.New("telegram client is not ready")
}

func (a *App) DeleteInviteLink(peer *model.Peer, link string) error {
	if c := a.tgClient(); c != nil {
		return c.DeleteInviteLink(peer, link)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) BlockPeer(peer *model.Peer, blocked bool) {
	if c := a.tgClient(); c != nil {
		c.BlockPeer(peer, blocked)
	}
}

func (a *App) LoadBlockedPeers() {
	if c := a.tgClient(); c != nil {
		c.LoadBlockedPeers()
	}
}
