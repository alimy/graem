package app

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"time"

	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
)

func (a *App) StartQR() {
	if c := a.tgClient(); c != nil {
		c.StartQR()
	}
}

func (a *App) UsePhone() {
	if c := a.tgClient(); c != nil {
		c.UsePhone()
	}
}

func (a *App) SendCode(phone string) {
	if c := a.tgClient(); c != nil {
		c.SendCode(phone)
	}
}

func (a *App) ResendCode() {
	if c := a.tgClient(); c != nil {
		c.ResendCode()
	}
}

func (a *App) SubmitCode(code string) {
	if c := a.tgClient(); c != nil {
		c.SubmitCode(code)
	}
}

func (a *App) SubmitPassword(password string) {
	if c := a.tgClient(); c != nil {
		c.SubmitPassword(password)
	}
}

func (a *App) SubmitSignUp(first, last string) {
	if c := a.tgClient(); c != nil {
		c.SubmitSignUp(first, last)
	}
}

func (a *App) Logout() {
	if c := a.tgClient(); c != nil {
		c.Logout()
	}
}

func (a *App) LoadDialogs() {
	if c := a.tgClient(); c != nil {
		c.LoadDialogs()
	}
}

func (a *App) DeleteFolder(folderID int) {
	if c := a.tgClient(); c != nil {
		c.DeleteFolder(folderID)
	}
}

func (a *App) RenameFolder(folderID int, title, emoticon string) {
	if c := a.tgClient(); c != nil {
		c.RenameFolder(folderID, title, emoticon)
	}
}

func (a *App) UpdateFolderRules(folderID int, rules model.FolderFilters) {
	if c := a.tgClient(); c != nil {
		c.UpdateFolderRules(folderID, rules)
	}
}

func (a *App) CreateFolder(title, emoticon string, peers []*model.Peer, filters model.FolderFilters) {
	if c := a.tgClient(); c != nil {
		c.CreateFolder(title, emoticon, peers, filters)
	}
}

func (a *App) ReorderFolders(ids []int) {
	if c := a.tgClient(); c != nil {
		c.ReorderFolders(ids)
	}
}

func (a *App) SetFolderColor(folderID, color int) {
	if c := a.tgClient(); c != nil {
		c.SetFolderColor(folderID, color)
	}
}

func (a *App) LoadFolderDialogs(folderID int) {
	if c := a.tgClient(); c != nil {
		c.LoadFolderDialogs(folderID)
	}
}

func (a *App) LoadHistory(peer *model.Peer, topicID, offsetID, limit int) {
	if c := a.tgClient(); c != nil {
		c.LoadHistory(peer, topicID, offsetID, limit)
	}
}

func (a *App) LoadHistoryAt(peer *model.Peer, topicID, targetID int) {
	if c := a.tgClient(); c != nil {
		c.LoadHistoryAt(peer, topicID, targetID)
	}
}

func (a *App) LoadThemes() {
	if c := a.tgClient(); c != nil {
		c.LoadThemes()
	}
}

func (a *App) OnThemes(themes []model.CloudTheme) {
	a.post(func() {
		a.ui.OnThemes(themes)
	})
}

func (a *App) LoadTopics(peer *model.Peer) {
	if c := a.tgClient(); c != nil {
		c.LoadTopics(peer)
	}
}

func (a *App) CreateTopic(peer *model.Peer, title string) {
	if c := a.tgClient(); c != nil {
		c.CreateTopic(peer, title)
	}
}

func (a *App) RenameTopic(peer *model.Peer, topicID int, title string) error {
	if c := a.tgClient(); c != nil {
		return c.RenameTopic(peer, topicID, title)
	}
	return nil
}

func (a *App) SetTopicClosed(peer *model.Peer, topicID int, closed bool) error {
	if c := a.tgClient(); c != nil {
		return c.SetTopicClosed(peer, topicID, closed)
	}
	return nil
}

func (a *App) SetTopicPinned(peer *model.Peer, topicID int, pinned bool) error {
	if c := a.tgClient(); c != nil {
		return c.SetTopicPinned(peer, topicID, pinned)
	}
	return nil
}

func (a *App) SearchMessages(query string, opts model.SearchOptions) {
	if c := a.tgClient(); c != nil {
		c.SearchMessages(query, opts)
	}
}

func (a *App) SearchMessagesMore(query string, opts model.SearchOptions) {
	if c := a.tgClient(); c != nil {
		c.SearchMessagesMore(query, opts)
	}
}

func (a *App) SearchChat(peer *model.Peer, query string, opts model.SearchOptions) {
	if c := a.tgClient(); c != nil {
		c.SearchChat(peer, query, opts)
	}
}

func (a *App) SearchChatMore(peer *model.Peer, query string, opts model.SearchOptions) {
	if c := a.tgClient(); c != nil {
		c.SearchChatMore(peer, query, opts)
	}
}

func (a *App) SendText(peer *model.Peer, text string, replyTo, topicID int) int64 {
	if c := a.tgClient(); c != nil {
		return c.SendText(peer, text, replyTo, topicID)
	}
	return 0
}

func (a *App) SendStory(peer *model.Peer, path, caption string, pinned bool, privacy string, selected []*model.Peer, areas []model.StoryArea) error {
	if c := a.tgClient(); c != nil {
		return c.SendStory(peer, path, caption, pinned, privacy, selected, areas)
	}
	return nil
}

func (a *App) ExportStoryLink(peer *model.Peer, storyID int) (string, error) {
	if c := a.tgClient(); c != nil {
		return c.ExportStoryLink(peer, storyID)
	}
	return "", nil
}

func (a *App) ReportStory(peer *model.Peer, storyID int, reason string) error {
	if c := a.tgClient(); c != nil {
		return c.ReportStory(peer, storyID, reason)
	}
	return nil
}

func (a *App) SetPeerStoriesHidden(peer *model.Peer, hidden bool) error {
	if c := a.tgClient(); c != nil {
		return c.SetPeerStoriesHidden(peer, hidden)
	}
	return nil
}

func (a *App) InstallStickerPack(shortName string) error {
	if c := a.tgClient(); c != nil {
		return c.InstallStickerPack(shortName)
	}
	return nil
}

func (a *App) SummarizeMessage(peer *model.Peer, msgID int) (string, error) {
	if c := a.tgClient(); c != nil {
		return c.SummarizeMessage(peer, msgID)
	}
	return "", nil
}

func (a *App) LoadAIComposeTones() ([]model.AIComposeTone, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadAIComposeTones()
	}
	return nil, nil
}

func (a *App) ComposeWithAITone(text string, tone model.AIComposeTone) (string, error) {
	if c := a.tgClient(); c != nil {
		return c.ComposeWithAITone(text, tone)
	}
	return "", errors.New("AI compose is unavailable")
}

func (a *App) CreateAIComposeTone(title, prompt string) (model.AIComposeTone, error) {
	if c := a.tgClient(); c != nil {
		return c.CreateAIComposeTone(title, prompt)
	}
	return model.AIComposeTone{}, errors.New("AI compose tones are unavailable")
}

func (a *App) DeleteAIComposeTone(tone model.AIComposeTone) error {
	if c := a.tgClient(); c != nil {
		return c.DeleteAIComposeTone(tone)
	}
	return nil
}

func (a *App) ComposeWithAIStyle(text string, style model.AIComposeStyle) (string, error) {
	if c := a.tgClient(); c != nil {
		return c.ComposeWithAIStyle(text, style)
	}
	return "", errors.New("AI compose is unavailable")
}

func (a *App) SetAIChatStyle(peer *model.Peer, style *model.AIComposeStyle) error {
	if c := a.tgClient(); c != nil {
		return c.SetAIChatStyle(peer, style)
	}
	return nil
}

func (a *App) ComposeWithAI(text string, proofread, emojify bool, translateTo string) (string, error) {
	if c := a.tgClient(); c != nil {
		return c.ComposeWithAI(text, proofread, emojify, translateTo)
	}
	return "", nil
}

func (a *App) TranscribeVoice(peer *model.Peer, msgID int) (string, error) {
	if c := a.tgClient(); c != nil {
		return c.TranscribeVoice(peer, msgID)
	}
	return "", nil
}

func (a *App) UnpinAllMessages(peer *model.Peer) error {
	if c := a.tgClient(); c != nil {
		return c.UnpinAllMessages(peer)
	}
	return nil
}

func (a *App) LoadPinnedMessages(peer *model.Peer) ([]*model.Message, []*model.Peer, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadPinnedMessages(peer)
	}
	return nil, nil, nil
}

func (a *App) LoadWebAuthorizations() ([]model.WebAuthorization, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadWebAuthorizations()
	}
	return nil, nil
}

func (a *App) TerminateWebAuthorization(hash int64) error {
	if c := a.tgClient(); c != nil {
		return c.TerminateWebAuthorization(hash)
	}
	return nil
}

func (a *App) TerminateOtherWebAuthorizations() error {
	if c := a.tgClient(); c != nil {
		return c.TerminateOtherWebAuthorizations()
	}
	return nil
}

func (a *App) SetCloseFriends(ids []int64) error {
	if c := a.tgClient(); c != nil {
		return c.SetCloseFriends(ids)
	}
	return nil
}

func (a *App) LoadComments(peer *model.Peer, msgID int) (*model.Comments, []*model.Peer, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadComments(peer, msgID)
	}
	return nil, nil, nil
}

func (a *App) LoadRestrictedMembers(peer *model.Peer) ([]*model.Peer, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadRestrictedMembers(peer)
	}
	return nil, nil
}

func (a *App) InviteMemberByUsername(peer *model.Peer, username string) error {
	if c := a.tgClient(); c != nil {
		return c.InviteMemberByUsername(peer, username)
	}
	return nil
}

func (a *App) RestrictMember(peer, member *model.Peer, until time.Time) error {
	if c := a.tgClient(); c != nil {
		return c.RestrictMember(peer, member, until)
	}
	return nil
}

func (a *App) UnbanMember(peer, member *model.Peer) error {
	if c := a.tgClient(); c != nil {
		return c.UnbanMember(peer, member)
	}
	return nil
}

func (a *App) LoadStoryViews(peer *model.Peer, storyID int) (*model.StoryViews, []*model.Peer, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadStoryViews(peer, storyID)
	}
	return nil, nil, nil
}

func (a *App) LoadCommonChats(peer *model.Peer) ([]*model.Peer, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadCommonChats(peer)
	}
	return nil, nil
}

func (a *App) LoadSimilarChannels(peer *model.Peer) ([]*model.Peer, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadSimilarChannels(peer)
	}
	return nil, nil
}

func (a *App) LoadChannelBoosts(peer *model.Peer) (*model.ChannelBoosts, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadChannelBoosts(peer)
	}
	return nil, nil
}

func (a *App) LoadContentSettings() (model.ContentSettings, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadContentSettings()
	}
	return model.ContentSettings{}, nil
}

func (a *App) SetContentSettings(sensitiveEnabled bool) error {
	if c := a.tgClient(); c != nil {
		return c.SetContentSettings(sensitiveEnabled)
	}
	return nil
}

func (a *App) LoadNotifyDefaults() (model.NotifyDefaults, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadNotifyDefaults()
	}
	return model.NotifyDefaults{}, nil
}

func (a *App) SetNotifyDefault(kind string, settings model.NotifySettings) {
	if c := a.tgClient(); c != nil {
		c.SetNotifyDefault(kind, settings)
	}
}

func (a *App) LoadReactionsNotifySettings() (model.ReactionNotifySettings, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadReactionsNotifySettings()
	}
	return model.ReactionNotifySettings{}, nil
}

func (a *App) SetReactionsNotifySettings(settings model.ReactionNotifySettings) {
	if c := a.tgClient(); c != nil {
		c.SetReactionsNotifySettings(settings)
	}
}

func (a *App) LoadSponsoredMessages(peer *model.Peer) (*model.SponsoredMessages, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadSponsoredMessages(peer)
	}
	return nil, nil
}

func (a *App) ViewSponsoredMessage(randomID []byte) {
	if c := a.tgClient(); c != nil {
		c.ViewSponsoredMessage(randomID)
	}
}

func (a *App) ClickSponsoredMessage(randomID []byte) {
	if c := a.tgClient(); c != nil {
		c.ClickSponsoredMessage(randomID)
	}
}

func (a *App) QRCodeImage(text string) (image.Image, error) {
	return graemtg.QRCodeImage(text)
}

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

func (a *App) SendFile(peer *model.Peer, path, caption string, replyTo, topicID int) {
	if c := a.tgClient(); c != nil {
		c.SendFile(peer, path, caption, replyTo, topicID)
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
