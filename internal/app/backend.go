package app

import (
	"errors"
	"image"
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

func (a *App) ExportFolderInvite(folderID int, peers []*model.Peer, title string) (string, error) {
	if c := a.tgClient(); c != nil {
		return c.ExportFolderInvite(folderID, peers, title)
	}
	return "", errors.New("telegram client is not ready")
}

func (a *App) LoadFolderInvites(folderID int) ([]model.FolderLink, error) {
	if c := a.tgClient(); c != nil {
		return c.LoadFolderInvites(folderID)
	}
	return nil, errors.New("telegram client is not ready")
}

func (a *App) DeleteFolderInvite(folderID int, slug string) error {
	if c := a.tgClient(); c != nil {
		return c.DeleteFolderInvite(folderID, slug)
	}
	return errors.New("telegram client is not ready")
}

func (a *App) CheckFolderInvite(slug string) (*model.FolderInvite, []*model.Peer, error) {
	if c := a.tgClient(); c != nil {
		return c.CheckFolderInvite(slug)
	}
	return nil, nil, errors.New("telegram client is not ready")
}

func (a *App) JoinFolderInvite(slug string, peers []*model.Peer) error {
	if c := a.tgClient(); c != nil {
		return c.JoinFolderInvite(slug, peers)
	}
	return errors.New("telegram client is not ready")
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

func (a *App) CreateTopic(peer *model.Peer, title string, iconColor int) {
	if c := a.tgClient(); c != nil {
		c.CreateTopic(peer, title, iconColor)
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

func (a *App) InviteMembers(peer *model.Peer, members []*model.Peer) error {
	if c := a.tgClient(); c != nil {
		return c.InviteMembers(peer, members)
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

func (a *App) ReportSponsoredMessage(randomID, option []byte) (*model.SponsoredReportResult, error) {
	if c := a.tgClient(); c != nil {
		return c.ReportSponsoredMessage(randomID, option)
	}
	return nil, nil
}

func (a *App) QRCodeImage(text string) (image.Image, error) {
	return graemtg.QRCodeImage(text)
}
