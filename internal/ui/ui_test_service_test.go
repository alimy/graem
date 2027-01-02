package appui

import (
	"context"
	"errors"
	"image"
	"io"
	"time"

	"github.com/alimy/graem/internal/model"
)

func (f *fakeService) StartQR() { f.qrStarted = true }

func (f *fakeService) UsePhone() {}

func (f *fakeService) SendCode(phone string) { f.phone = phone }

func (f *fakeService) ResendCode() { f.resendCodes++ }

func (f *fakeService) SubmitCode(code string) { f.code = code }

func (f *fakeService) SubmitPassword(password string) { f.password = password }

func (f *fakeService) SubmitSignUp(first, last string) { f.first, f.last = first, last }

func (f *fakeService) Logout() {}

func (f *fakeService) LoadDialogs() {}

func (f *fakeService) LoadHistory(p *model.Peer, topicID, _, _ int) {
	if p != nil {
		f.historyLoads = append(f.historyLoads, p.Key)
		f.historyTopics = append(f.historyTopics, topicID)
	}
}

func (f *fakeService) RefreshMessages(*model.Peer, []int) {}

func (f *fakeService) LoadHistoryAt(p *model.Peer, topicID, targetID int) {
	if p != nil {
		f.historyAt = append(f.historyAt, searchTarget{peer: p.Key, topic: topicID, id: targetID})
	}
}

func (f *fakeService) LoadTopics(p *model.Peer) {
	if p != nil {
		f.topicLoads = append(f.topicLoads, p.Key)
	}
}

func (f *fakeService) CreateTopic(p *model.Peer, title string, iconColor int) {
	if p != nil {
		f.createdTopicPeer, f.createdTopicTitle, f.createdTopicColor = p.Key, title, iconColor
	}
}

func (f *fakeService) RenameTopic(p *model.Peer, topicID int, title string) error {
	if p != nil {
		f.topicRenamePeer = p.Key
	}
	f.topicRenameID = topicID
	f.topicRenameTitle = title
	return f.topicActionErr
}

func (f *fakeService) SetTopicClosed(p *model.Peer, topicID int, closed bool) error {
	f.topicClosedID = topicID
	f.topicClosedValue = closed
	return f.topicActionErr
}

func (f *fakeService) SetTopicPinned(p *model.Peer, topicID int, pinned bool) error {
	f.topicPinnedID = topicID
	f.topicPinnedValue = pinned
	return f.topicActionErr
}

func (f *fakeService) SearchMessages(query string, opts model.SearchOptions) {
	f.searches = append(f.searches, query)
	f.searchFilters = append(f.searchFilters, opts.Filter)
	f.searchOptions = append(f.searchOptions, opts)
}

func (f *fakeService) SearchMessagesMore(query string, _ model.SearchOptions) {
	f.searchesMore = append(f.searchesMore, query)
}

func (f *fakeService) SearchChat(p *model.Peer, query string, opts model.SearchOptions) {
	if p != nil {
		f.chatSearches = append(f.chatSearches, chatSearch{peer: p.Key, query: query})
		f.chatSearchOptions = append(f.chatSearchOptions, opts)
	}
}

func (f *fakeService) SearchChatMore(p *model.Peer, query string, _ model.SearchOptions) {
	if p != nil {
		f.chatSearchesMore = append(f.chatSearchesMore, chatSearch{peer: p.Key, query: query})
	}
}

func searchOptionsAll() model.SearchOptions {
	return model.SearchOptions{Filter: model.SearchFilterAll, FolderID: -1}
}

func searchOptionsPhotos() model.SearchOptions {
	return model.SearchOptions{Filter: model.SearchFilterPhotos, FolderID: -1}
}

func (f *fakeService) SendText(_ *model.Peer, text string, _ int, topicID int) int64 {
	f.sent = append(f.sent, text)
	f.sentTopics = append(f.sentTopics, topicID)
	f.silentSent = append(f.silentSent, false)
	return int64(len(f.sent) + 100)
}

func (f *fakeService) SendTextSilent(_ *model.Peer, text string, _ int, topicID int) int64 {
	f.sent = append(f.sent, text)
	f.sentTopics = append(f.sentTopics, topicID)
	f.silentSent = append(f.silentSent, true)
	return int64(len(f.sent) + 100)
}

func (f *fakeService) SendTextStyled(_ *model.Peer, text string, entities []model.Entity, _ int, topicID int, silent bool, effect int64) int64 {
	f.sent = append(f.sent, text)
	f.sentTopics = append(f.sentTopics, topicID)
	f.silentSent = append(f.silentSent, silent)
	f.sentEntities = append(f.sentEntities, entities)
	f.sentEffect = effect
	return int64(len(f.sent) + 100)
}

func (f *fakeService) LoadAvailableEffects() ([]model.MessageEffect, error) {
	return f.effects, f.effectsErr
}

func (f *fakeService) SendAudio(peer *model.Peer, path, caption string, replyTo, topicID int) {
	if peer != nil {
		f.audioPeer = peer.Key
	}
	f.audioPath, f.audioCaption = path, caption
}

func (f *fakeService) QRCodeImage(text string) (image.Image, error) {
	f.qrText = text
	return image.NewRGBA(image.Rect(0, 0, 16, 16)), f.qrErr
}

func (f *fakeService) LoadChannelBoosts(peer *model.Peer) (*model.ChannelBoosts, error) {
	if peer != nil {
		f.boostsPeer = peer.Key
	}
	return f.boosts, f.boostsErr
}

func (f *fakeService) LoadContentSettings() (model.ContentSettings, error) {
	return f.contentSettings, f.contentSettingsErr
}

func (f *fakeService) SetContentSettings(sensitiveEnabled bool) error {
	f.contentSettingsSaved = append(f.contentSettingsSaved, sensitiveEnabled)
	return nil
}

func (f *fakeService) LoadNotifyDefaults() (model.NotifyDefaults, error) {
	return f.notifyDefaults, f.notifyDefaultsErr
}

func (f *fakeService) SetNotifyDefault(kind string, settings model.NotifySettings) {
	f.notifyDefaultsSaved = append(f.notifyDefaultsSaved, model.NotifyDefaultSave{Kind: kind, Settings: settings})
}

func (f *fakeService) LoadReactionsNotifySettings() (model.ReactionNotifySettings, error) {
	return f.reactionNotify, f.reactionNotifyErr
}

func (f *fakeService) SetReactionsNotifySettings(settings model.ReactionNotifySettings) {
	f.reactionNotifySaves = append(f.reactionNotifySaves, settings)
}

func (f *fakeService) LoadSponsoredMessages(peer *model.Peer) (*model.SponsoredMessages, error) {
	if peer != nil {
		f.sponsoredPeer = peer.Key
	}
	return f.sponsored, f.sponsoredErr
}

func (f *fakeService) ViewSponsoredMessage(randomID []byte) {
	f.sponsoredViewed = append(f.sponsoredViewed, append([]byte(nil), randomID...))
}

func (f *fakeService) ClickSponsoredMessage(randomID []byte) {
	f.sponsoredClicked = append(f.sponsoredClicked, append([]byte(nil), randomID...))
}

func (f *fakeService) SummarizeMessage(peer *model.Peer, msgID int) (string, error) {
	if peer != nil {
		f.summaryPeer = peer.Key
	}
	f.summaryMsgID = msgID
	return f.summaryText, f.summaryErr
}

func (f *fakeService) LoadAIComposeTones() ([]model.AIComposeTone, error) {
	return f.aiTones, f.aiTonesErr
}

func (f *fakeService) CreateAIComposeTone(title, prompt string) (model.AIComposeTone, error) {
	f.aiToneCreateTitle, f.aiToneCreatePrompt = title, prompt
	return f.aiToneCreated, f.aiToneCreateErr
}

func (f *fakeService) DeleteAIComposeTone(tone model.AIComposeTone) error {
	f.aiToneDeleted = tone
	return f.aiToneDeleteErr
}

func (f *fakeService) ComposeWithAIStyle(text string, style model.AIComposeStyle) (string, error) {
	f.aiStyleSaved = append(f.aiStyleSaved, style)
	return f.aiStyleText, f.aiStyleErr
}

func (f *fakeService) SetAIChatStyle(peer *model.Peer, style *model.AIComposeStyle) error {
	if peer != nil {
		f.aiChatStylePeer = peer.Key
	}
	f.aiChatStyle = style
	return f.aiChatStyleErr
}

func (f *fakeService) ComposeWithAITone(text string, tone model.AIComposeTone) (string, error) {
	f.aiToneSaved = append(f.aiToneSaved, tone)
	return f.aiToneText, f.aiToneErr
}

func (f *fakeService) ComposeWithAI(text string, proofread, emojify bool, translateTo string) (string, error) {
	f.aiText, f.aiProofread, f.aiEmojify, f.aiTranslate = text, proofread, emojify, translateTo
	return f.aiResult, f.aiErr
}

func (f *fakeService) TranscribeVoice(peer *model.Peer, msgID int) (string, error) {
	if peer != nil {
		f.transcribePeer = peer.Key
	}
	f.transcribeMsgID = msgID
	return f.transcribeText, f.transcribeErr
}

func (f *fakeService) UnpinAllMessages(peer *model.Peer) error {
	if peer != nil {
		f.unpinnedAllPeer = peer.Key
	}
	return f.unpinAllErr
}

func (f *fakeService) LoadPinnedMessages(peer *model.Peer) ([]*model.Message, []*model.Peer, error) {
	if peer != nil {
		f.pinnedListPeer = peer.Key
	}
	return f.pinnedList, f.pinnedListPeers, f.pinnedListErr
}

func (f *fakeService) LoadWebAuthorizations() ([]model.WebAuthorization, error) {
	return f.websites, f.websitesErr
}

func (f *fakeService) TerminateWebAuthorization(hash int64) error {
	f.terminatedWebHash = hash
	return f.websitesErr
}

func (f *fakeService) TerminateOtherWebAuthorizations() error {
	f.terminatedAllWebsites = true
	return f.websitesErr
}

func (f *fakeService) SetCloseFriends(ids []int64) error {
	f.closeFriends = append([]int64(nil), ids...)
	return f.closeFriendsErr
}

func (f *fakeService) LoadComments(peer *model.Peer, msgID int) (*model.Comments, []*model.Peer, error) {
	if peer != nil {
		f.commentsPeer = peer.Key
	}
	f.commentsID = msgID
	return f.commentsData, f.commentsPeers, f.commentsErr
}

func (f *fakeService) LoadRestrictedMembers(peer *model.Peer) ([]*model.Peer, error) {
	if peer != nil {
		f.restrictedPeer = peer.Key
	}
	return f.restricted, f.restrictedErr
}

func (f *fakeService) UnbanMember(peer, member *model.Peer) error {
	if peer != nil {
		f.unbanPeer = peer.Key
	}
	if member != nil {
		f.unbanMember = member.Key
	}
	return f.unbanErr
}

func (f *fakeService) ExportStoryLink(peer *model.Peer, storyID int) (string, error) {
	if peer != nil {
		f.storyActionPeer = peer.Key
	}
	f.storyActionID = storyID
	return f.storyLink, f.storyActionErr
}

func (f *fakeService) ReportStory(peer *model.Peer, storyID int, reason string) error {
	if peer != nil {
		f.storyActionPeer = peer.Key
	}
	f.storyActionID = storyID
	f.storyReportReason = reason
	return f.storyActionErr
}

func (f *fakeService) SetPeerStoriesHidden(peer *model.Peer, hidden bool) error {
	if peer != nil {
		f.storyActionPeer = peer.Key
	}
	f.storyHidden = hidden
	return f.storyActionErr
}

func (f *fakeService) LoadStoryViews(peer *model.Peer, storyID int) (*model.StoryViews, []*model.Peer, error) {
	if peer != nil {
		f.storyViewsPeer = peer.Key
	}
	f.storyViewsID = storyID
	return f.storyViews, f.storyViewsPeers, f.storyViewsErr
}

func (f *fakeService) LoadCommonChats(peer *model.Peer) ([]*model.Peer, error) {
	if peer != nil {
		f.relatedPeer = peer.Key
		f.relatedKind = "common"
	}
	return f.related, f.relatedErr
}

func (f *fakeService) LoadSimilarChannels(peer *model.Peer) ([]*model.Peer, error) {
	if peer != nil {
		f.relatedPeer = peer.Key
		f.relatedKind = "similar"
	}
	return f.related, f.relatedErr
}

func (f *fakeService) LoadChannelStats(peer *model.Peer) (*model.ChannelStats, []*model.Peer, error) {
	if peer != nil {
		f.statsPeer = peer.Key
	}
	return f.stats, f.statsPeers, f.statsErr
}

func (f *fakeService) TransferChatOwner(peer, member *model.Peer, password string) error {
	if peer != nil {
		f.transferPeer = peer.Key
	}
	if member != nil {
		f.transferMember = member.Key
	}
	f.transferPassword = password
	return f.transferErr
}

func (f *fakeService) SendTextScheduled(_ *model.Peer, text string, when time.Time, replyTo, _, repeat int) int64 {
	f.scheduledText, f.scheduledWhen, f.scheduledReply, f.scheduledRepeat = text, when, replyTo, repeat
	return 1
}

func (f *fakeService) ReplaceScheduledMedia(_ *model.Peer, id int, path, caption string, when time.Time, repeat int) {
	f.replacedMedia = &scheduledMediaReplacement{id: id, path: path, caption: caption, date: when, repeat: repeat}
}

func (f *fakeService) EditScheduled(_ *model.Peer, id int, text string, when time.Time, repeat int) {
	f.editedScheduledID, f.editedScheduledText = id, text
	f.editedScheduledWhen, f.editedScheduledRepeat = when, repeat
}

func (f *fakeService) LoadScheduled(p *model.Peer) {
	if p != nil {
		f.scheduledLoads = append(f.scheduledLoads, p.Key)
	}
}

func (f *fakeService) DeleteScheduled(_ *model.Peer, ids []int) {
	f.deletedScheduled = append(f.deletedScheduled, ids...)
}

func (f *fakeService) SendScheduledNow(_ *model.Peer, ids []int) {
	f.sentScheduled = append(f.sentScheduled, ids...)
}

func (f *fakeService) SendFile(peer *model.Peer, path, caption string, replyTo, topicID int, spoiler bool) {
	f.files = append(f.files, "file")
	if peer != nil {
		f.uploadPeer = peer.Key
	}
	f.uploadPath, f.uploadCaption = path, caption
	f.uploadSpoiler = spoiler
}

func (f *fakeService) EditMessage(*model.Peer, int, string) {}

func (f *fakeService) UpdateProfile(first, last, bio string) {
	f.profileFirst, f.profileLast, f.profileBio = first, last, bio
}

func (f *fakeService) SendStory(peer *model.Peer, path, caption string, pinned bool, privacy string, selected []*model.Peer, areas []model.StoryArea) error {
	if peer != nil {
		f.storyPostedPeer = peer.Key
	}
	f.storyPostedPath, f.storyPostedCaption, f.storyPostedPinned = path, caption, pinned
	f.storyPostedPrivacy = privacy
	f.storyPostedSelected = append([]*model.Peer(nil), selected...)
	f.storyPostedAreas = append([]model.StoryArea(nil), areas...)
	return f.storyPostErr
}

func (f *fakeService) LoadAdminLog(peer *model.Peer, query string) ([]model.AdminLogEvent, []*model.Peer, error) {
	if peer != nil {
		f.adminLogPeer = peer.Key
	}
	f.adminLogQuery = query
	return f.adminLogEvents, f.adminLogPeers, f.adminLogErr
}

func (f *fakeService) LoadGroupSettings(peer *model.Peer) (model.GroupPermissions, int, error) {
	perms := f.groupPerms
	if !perms.SendMessages && !perms.SendMedia && !perms.SendStickers && !perms.SendGifs &&
		!perms.SendInline && !perms.EmbedLinks && !perms.SendPolls && !perms.ChangeInfo &&
		!perms.InviteUsers && !perms.PinMessages && !perms.ManageTopics {
		perms = model.DefaultGroupPermissions()
	}
	return perms, f.groupSlow, f.groupSettingsErr
}

func (f *fakeService) SaveGroupPermissions(peer *model.Peer, perms model.GroupPermissions) error {
	if peer != nil {
		f.savedGroupPeer = peer.Key
	}
	f.savedGroupPerms = perms
	return f.groupSettingsErr
}

func (f *fakeService) SetSlowMode(peer *model.Peer, seconds int) error {
	if peer != nil {
		f.savedSlowPeer = peer.Key
	}
	f.savedSlowSeconds = seconds
	return f.groupSettingsErr
}

func (f *fakeService) LoadDefaultHistoryTTL() (int, error) {
	return f.globalTTL, f.globalTTLErr
}

func (f *fakeService) SetDefaultHistoryTTL(period int) error {
	f.globalTTL = period
	return f.globalTTLErr
}

func (f *fakeService) LoadBusinessLinks() ([]model.BusinessLink, error) {
	return f.businessLinks, f.businessErr
}

func (f *fakeService) CreateBusinessLink(message, title string) (model.BusinessLink, error) {
	f.createdBusinessMsg, f.createdBusinessTitle = message, title
	if f.businessErr != nil {
		return model.BusinessLink{}, f.businessErr
	}
	return model.BusinessLink{Link: "https://t.me/m/new", Slug: "new", Message: message, Title: title}, nil
}

func (f *fakeService) DeleteBusinessLink(link string) error {
	f.deletedBusinessLink = link
	return f.businessErr
}

func (f *fakeService) PressBotButton(peer *model.Peer, msgID int, data []byte) (string, string, error) {
	if peer != nil {
		f.botButtonPeer = peer.Key
	}
	f.botButtonMsgID = msgID
	f.botButtonData = append([]byte(nil), data...)
	return f.botButtonMessage, f.botButtonURL, f.botButtonErr
}

func (f *fakeService) LoadStars() (model.StarsState, error) {
	return f.starsState, f.starsErr
}

func (f *fakeService) ReadStory(peer *model.Peer, storyID int) error {
	if peer != nil {
		f.readStoryPeer = peer.Key
	}
	f.readStoryID = storyID
	return nil
}

func (f *fakeService) ToggleStoryPinned(peer *model.Peer, storyID int, pinned bool) error {
	if peer != nil {
		f.pinnedStoryPeer = peer.Key
	}
	f.pinnedStoryID = storyID
	f.pinnedStoryValue = pinned
	return nil
}

func (f *fakeService) SendStoryReaction(peer *model.Peer, storyID int, emoji string) error {
	if peer != nil {
		f.storyReactionPeer = peer.Key
	}
	f.storyReactionID = storyID
	f.storyReactionEmoji = emoji
	return f.storyReactionErr
}

func (f *fakeService) DeletePasskey(id string) error {
	f.deletedPasskey = id
	return f.deletePasskeyErr
}

func (f *fakeService) StartCall(peer *model.Peer) {
	if peer != nil {
		f.callStartedPeer = peer.Key
	}
}

func (f *fakeService) AcceptCall() { f.callAccepted = true }

func (f *fakeService) RejectCall() { f.callRejected = true }

func (f *fakeService) EndCall() { f.callEnded = true }

func (f *fakeService) SetCallRating(peer *model.Peer, rating int, comment string) error {
	if peer != nil {
		f.callRatingPeer = peer.Key
	}
	f.callRatingValue, f.callRatingComment = rating, comment
	return f.callRatingErr
}

func (f *fakeService) ReportSponsoredMessage(randomID, option []byte) (*model.SponsoredReportResult, error) {
	f.sponsoredReportRandomID = append([]byte(nil), randomID...)
	f.sponsoredReportOption = append([]byte(nil), option...)
	f.sponsoredReportCalls++
	return f.sponsoredReportResult, f.sponsoredReportErr
}

func (f *fakeService) ReportPeer(peer *model.Peer) error {
	if peer != nil {
		f.reportedPeer = peer.Key
	}
	return f.reportErr
}

func (f *fakeService) BlockPeer(peer *model.Peer, blocked bool) {
	if peer != nil {
		f.blockedPeer = peer.Key
	}
	f.blockedValue = blocked
	f.blockCalls++
}

func (f *fakeService) LoadBlockedPeers() {
	f.loadBlockedCalls++
}

func (f *fakeService) CheckUsername(username string) (bool, error) {
	f.checkedUsername = username
	if f.usernameCheckErr != nil {
		return false, f.usernameCheckErr
	}
	return !f.usernameTaken, nil
}

func (f *fakeService) UpdateUsername(username string) {
	f.profileUsername = username
}

func (f *fakeService) UploadProfilePhoto(path string) {
	f.profilePhoto = path
}

func (f *fakeService) UploadPeerPhoto(p *model.Peer, path string) {
	if p != nil {
		f.peerPhotoPath = path
	}
}

func (f *fakeService) EditPeerInfo(p *model.Peer, title, about string) {
	if p != nil {
		f.editedPeer, f.editedTitle, f.editedAbout = p.Key, title, about
	}
}

func (f *fakeService) ResolveUsername(username string, messageID int) {
	f.resolvedUsername, f.resolvedMessage = username, messageID
}

func (f *fakeService) LoadMembers(p *model.Peer) {
	if p != nil {
		f.memberLoads = append(f.memberLoads, p.Key)
	}
}

func (f *fakeService) RemoveMember(peer, member *model.Peer) {
	if peer != nil && member != nil {
		f.removedFrom, f.removedMember = peer.Key, member.Key
	}
}

func (f *fakeService) PromoteMember(peer, member *model.Peer, rights model.AdminRights, rank string) {
	if peer != nil && member != nil {
		f.promotedPeer, f.promotedMember = peer.Key, member.Key
		f.promotedRights, f.promotedRank = rights, rank
	}
}

func (f *fakeService) DemoteMember(peer, member *model.Peer) {
	if peer != nil && member != nil {
		f.demotedPeer, f.demotedMember = peer.Key, member.Key
	}
}

func (f *fakeService) LoadJoinRequests(p *model.Peer) {
	if p != nil {
		f.joinLoads = append(f.joinLoads, p.Key)
	}
}

func (f *fakeService) ResolveJoinRequest(_, user *model.Peer, approve bool) {
	if user != nil {
		f.resolvedJoinUser, f.resolvedJoinOK = user.Key, approve
	}
}

func (f *fakeService) AddContact(phone, first, last string) {
	f.contactPhone, f.contactFirst, f.contactLast = phone, first, last
}

func (f *fakeService) SaveContact(_ *model.Peer, phone, first, last, note string) {
	f.contactPhone, f.contactFirst, f.contactLast, f.contactNote = phone, first, last, note
	f.contactSaved = true
}

func (f *fakeService) DeleteContact(p *model.Peer) {
	if p != nil {
		f.deletedContact = p.Key
	}
}

func (f *fakeService) SetArchived(p *model.Peer, archived bool) {
	if p != nil {
		f.archivedPeer, f.archived = p.Key, archived
	}
}

func (f *fakeService) LoadFolderDialogs(folderID int) {
	f.folderLoads = append(f.folderLoads, folderID)
}

func (f *fakeService) DeleteFolder(folderID int) {
	f.deletedFolder = folderID
}

func (f *fakeService) UpdateFolderRules(folderID int, rules model.FolderFilters) {
	f.folderRulesID = folderID
	f.folderRules = rules
}

func (f *fakeService) RenameFolder(folderID int, title, emoticon string) {
	f.renamedFolderID, f.renamedTitle, f.renamedEmoji = folderID, title, emoticon
}

func (f *fakeService) SetFolderColor(folderID, color int) {
	f.folderColorID, f.folderColor = folderID, color
}

func (f *fakeService) ReorderFolders(ids []int) {
	f.folderOrder = append([]int(nil), ids...)
}

func (f *fakeService) CreateFolder(title, emoticon string, peers []*model.Peer, filters model.FolderFilters) {
	f.createdFolderTitle, f.createdFolderEmoji = title, emoticon
	f.createdFolderPeers = nil
	for _, peer := range peers {
		if peer != nil {
			f.createdFolderPeers = append(f.createdFolderPeers, peer.Key)
		}
	}
	f.createdFolderFilters = filters
}

func (f *fakeService) ForwardMessages(to, from *model.Peer, ids []int, opts model.ForwardOptions) {
	if to == nil || from == nil {
		return
	}
	f.forwards = append(f.forwards, forwardedMessage{to: to.Key, from: from.Key, ids: append([]int(nil), ids...), opts: opts})
}

func (f *fakeService) DeleteMessages(*model.Peer, []int) {}

func (f *fakeService) PinMessage(*model.Peer, int, bool) {}

func (f *fakeService) SendReaction(peer *model.Peer, msgID int, emoji string, documentID int64) {
	if peer != nil {
		f.reactionPeer, f.reactionMsgID, f.reactionEmoji = peer.Key, msgID, emoji
		f.reactionDocID = documentID
	}
}

func (f *fakeService) LoadCustomEmoji(ids []int64) ([]model.Sticker, error) {
	f.emojiIDs = append([]int64(nil), ids...)
	return f.emojiDocs, f.emojiErr
}

func (f *fakeService) LoadReactionList(peer *model.Peer, msgID int) ([]model.ReactionUser, error) {
	f.reactionUsersPeer, f.reactionUsersMsgID = peer, msgID
	return f.reactionUsers, f.reactionErr
}

func (f *fakeService) VotePoll(peer *model.Peer, msgID int, options [][]byte) {
	if peer != nil {
		f.votePeer, f.voteMsgID = peer.Key, msgID
	}
	f.voteOptions = append([][]byte(nil), options...)
}

func (f *fakeService) LoadPollVotes(peer *model.Peer, msgID int, option []byte) ([]model.PollVoter, error) {
	if peer != nil {
		f.pollVotersPeer = peer.Key
	}
	f.pollVotersMsgID = msgID
	f.pollVotersOption = append([]byte(nil), option...)
	return f.pollVoters, f.pollVotersErr
}

func (f *fakeService) ReadHistory(*model.Peer, int) {}

func (f *fakeService) ReadReactions(peer *model.Peer, topicID int) {
	if peer != nil {
		f.readReactionPeer, f.readReactionTopic = peer.Key, topicID
	}
}

func (f *fakeService) SetTyping(*model.Peer, int) {}

func (f *fakeService) MarkDialogUnread(peer *model.Peer, unread bool) {
	if peer != nil {
		f.unreadPeer = peer.Key
	}
	f.unreadState = unread
}

func (f *fakeService) SetNotifySettings(peer *model.Peer, settings model.NotifySettings) {
	if peer != nil {
		f.notifyPeer = peer.Key
	}
	f.notifySettings = append(f.notifySettings, settings)
}

func (f *fakeService) SendLocation(peer *model.Peer, lat, lon float64, title, address, caption string, replyTo, topicID int) {
	if peer != nil {
		f.locationPeer = peer.Key
	}
	f.locationLat, f.locationLon = lat, lon
	f.locationTitle, f.locationAddress = title, address
	f.locationCaption = caption
	f.locationReply, f.locationTopic = replyTo, topicID
}

func (f *fakeService) CreatePoll(peer *model.Peer, draft model.PollDraft, replyTo, topicID int) {
	if peer != nil {
		f.pollPeer = peer.Key
	}
	f.pollDraft = draft
	f.pollReply, f.pollTopic = replyTo, topicID
}

func (f *fakeService) ClosePoll(peer *model.Peer, msgID int, poll *model.Poll) {
	if peer != nil {
		f.pollClosedPeer = peer.Key
	}
	f.pollClosedID = msgID
	f.pollClosed = poll
}

func (f *fakeService) CreateTodo(peer *model.Peer, draft model.TodoDraft, replyTo, topicID int) {
	if peer != nil {
		f.todoPeer = peer.Key
	}
	f.todoDraft = draft
	f.todoReply, f.todoTopic = replyTo, topicID
}

func (f *fakeService) ToggleTodo(peer *model.Peer, msgID int, ids []int, done bool) {
	f.todoToggleMsg = msgID
	f.todoToggleIDs = append([]int(nil), ids...)
	f.todoToggleDone = done
}

func (f *fakeService) SendContact(peer, contact *model.Peer, caption string, replyTo, topicID int) {
	if peer != nil {
		f.contactSendPeer = peer.Key
	}
	if contact != nil {
		f.contactSendContact = contact.Key
	}
	f.contactSendCaption = caption
	f.contactSendReply, f.contactSendTopic = replyTo, topicID
}

func (f *fakeService) PinDialog(*model.Peer, bool) {}

func (f *fakeService) DeleteChat(*model.Peer, bool) {}

func (f *fakeService) ClearHistory(*model.Peer) {}

func (f *fakeService) GetFullPeer(p *model.Peer) {
	if p != nil {
		f.fullPeerLoads = append(f.fullPeerLoads, p.Key)
	}
}

func (f *fakeService) Download(context.Context, model.MediaLocation) ([]byte, error) {
	if f.download == nil {
		return nil, errors.New("no media in test")
	}
	return f.download, nil
}

func (f *fakeService) StreamMedia(_ context.Context, _ model.MediaLocation, offset int64, w io.Writer) error {
	if f.download == nil {
		return errors.New("no media in test")
	}
	f.streamOffset = offset
	if offset >= int64(len(f.download)) {
		return nil
	}
	_, err := w.Write(f.download[offset:])
	return err
}

func (f *fakeService) DownloadWithProgress(ctx context.Context, loc model.MediaLocation, progress func(done, total int64)) ([]byte, error) {
	if f.downloadHold {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if progress != nil {
		progress(int64(len(f.download)), int64(len(f.download)))
	}
	return f.Download(ctx, loc)
}

func (f *fakeService) ExportHistory(peer *model.Peer, since time.Time) ([]*model.Message, []*model.Peer, error) {
	return f.exportMessages, f.exportPeers, f.exportErr
}

func (f *fakeService) InlineQuery(peer *model.Peer, username, query string) (*model.InlineResults, error) {
	f.inlineUser, f.inlineText = username, query
	return f.inlineResults, f.inlineErr
}

func (f *fakeService) InlineQueryPage(peer *model.Peer, username, query, offset string) (*model.InlineResults, error) {
	if f.inlinePages != nil && offset != "" {
		f.inlinePageOffsets = append(f.inlinePageOffsets, offset)
		return f.inlinePages[0], nil
	}
	return f.InlineQuery(peer, username, query)
}

func (f *fakeService) SendInlineResult(peer *model.Peer, queryID int64, resultID string, replyTo, topicID int) int64 {
	f.inlineSentQuery, f.inlineSentResult = queryID, resultID
	return 1
}

func (f *fakeService) RestrictMember(peer, member *model.Peer, until time.Time) error {
	if peer != nil {
		f.restrictedMemberPeer = peer.Key
	}
	if member != nil {
		f.restrictedMemberKey = member.Key
	}
	f.restrictUntil = until
	return f.restrictMemberErr
}

func (f *fakeService) ExportFolderInvite(folderID int, peers []*model.Peer, title string) (string, error) {
	f.folderInviteID = folderID
	f.folderInvitePeers = nil
	for _, peer := range peers {
		if peer != nil {
			f.folderInvitePeers = append(f.folderInvitePeers, peer.Key)
		}
	}
	return f.folderInviteURL, f.folderInviteErr
}

func (f *fakeService) LoadFolderInvites(folderID int) ([]model.FolderLink, error) {
	f.folderLinksID = folderID
	return f.folderLinks, f.folderLinksErr
}

func (f *fakeService) DeleteFolderInvite(folderID int, slug string) error {
	f.folderLinkDeleteID = folderID
	f.folderLinkDeleteSlug = slug
	return f.folderLinkDeleteErr
}

func (f *fakeService) CheckFolderInvite(slug string) (*model.FolderInvite, []*model.Peer, error) {
	return f.folderInvite, f.folderInviteCheckPeers, f.folderInviteCheckErr
}

func (f *fakeService) JoinFolderInvite(slug string, peers []*model.Peer) error {
	f.folderInviteJoinSlug = slug
	f.folderInviteJoinPeers = nil
	for _, peer := range peers {
		if peer != nil {
			f.folderInviteJoinPeers = append(f.folderInviteJoinPeers, peer.Key)
		}
	}
	return f.folderInviteJoinErr
}

func (f *fakeService) LoadAvailableReactions() ([]string, error) {
	return f.availableReactions, f.availableReactionsErr
}

func (f *fakeService) InviteMemberByUsername(peer *model.Peer, username string) error {
	if peer != nil {
		f.invitedMemberPeer = peer.Key
	}
	f.invitedMemberUsername = username
	f.invitedMemberUsernames = append(f.invitedMemberUsernames, username)
	if f.inviteMemberFail[username] {
		return errors.New("user not found")
	}
	return f.inviteMemberErr
}

func (f *fakeService) InviteMembers(peer *model.Peer, members []*model.Peer) error {
	if peer != nil {
		f.invitedMembersPeer = peer.Key
	}
	f.invitedMembers = nil
	for _, member := range members {
		if member != nil {
			f.invitedMembers = append(f.invitedMembers, member.Key)
		}
	}
	return f.invitedMembersErr
}

func (f *fakeService) ReorderStickerSets(ids []int64) error {
	f.reorderedStickerIDs = append([]int64(nil), ids...)
	return f.reorderStickerErr
}

func (f *fakeService) LoadStickerSets() ([]model.StickerSet, error) {
	return f.stickerSets, f.stickerErr
}

func (f *fakeService) LoadStickerSet(set model.StickerSet) ([]model.Sticker, error) {
	return f.stickerSetDocs[set.ID], f.stickerErr
}

func (f *fakeService) TranslateMessage(peer *model.Peer, msgID int, toLang string) (string, error) {
	f.translatedPeer, f.translatedMsgID, f.translatedLang = peer, msgID, toLang
	return f.translation, f.translationErr
}

func (f *fakeService) SearchStickers(query string) ([]model.Sticker, error) {
	out, _, err := f.SearchStickersPage(query, 0)
	return out, err
}

func (f *fakeService) SearchStickersPage(query string, offset int) ([]model.Sticker, int, error) {
	if offset > 0 {
		f.stickerSearchPageOffsets = append(f.stickerSearchPageOffsets, offset)
		return f.stickerSearchMoreResults, 0, f.stickerSearchErr
	}
	f.stickerSearchQuery = query
	return f.stickerSearchResults, f.stickerSearchNext, f.stickerSearchErr
}

func (f *fakeService) SendSticker(peer *model.Peer, sticker model.Sticker, replyTo, topicID int) int64 {
	f.sentSticker = sticker
	return 1
}

func (f *fakeService) LoadSavedGifs() ([]model.Sticker, error) {
	return f.savedGifs, f.savedGifsErr
}

func (f *fakeService) SendGif(peer *model.Peer, gif model.Sticker, replyTo, topicID int) int64 {
	f.sentGif = gif
	return 1
}

func (f *fakeService) RemoveSavedGif(gif model.Sticker) error {
	f.removedGif = gif
	return f.removeGifErr
}

func (f *fakeService) LoadPrivacy() ([]model.PrivacySetting, error) {
	return f.privacySettings, f.privacyErr
}

func (f *fakeService) SetPrivacy(key, value string, allow, disallow []model.PrivacyUser) error {
	f.privacySetKey, f.privacySetValue = key, value
	f.privacyAllow, f.privacyDisallow = allow, disallow
	return f.privacySetErr
}

func (f *fakeService) LoadAuthorizations() ([]model.Authorization, error) {
	return f.authorizations, f.authErr
}

func (f *fakeService) TerminateAuthorization(hash int64) error {
	f.terminatedHash = hash
	return f.terminateErr
}

func (f *fakeService) TerminateOtherAuthorizations() error {
	f.terminatedOthers++
	return f.terminateOthersErr
}

func (f *fakeService) LoadTwoStepState() (model.TwoStepState, error) {
	return f.twoStepState, f.twoStepStateErr
}

func (f *fakeService) UpdateTwoStepPassword(current, next, hint string) error {
	f.twoStepCurrent, f.twoStepNew, f.twoStepHint = current, next, hint
	return f.twoStepUpdateErr
}

func (f *fakeService) LoadPeerPreview(peer *model.Peer) (*model.PeerPreview, error) {
	return f.peerPreview, f.peerPreviewErr
}

func (f *fakeService) PayMessage(peer *model.Peer, msgID int) error {
	if peer != nil {
		f.payPeer = peer.Key
	}
	f.payMsgID = msgID
	return f.payErr
}

func (f *fakeService) LoadStoriesArchive(peer *model.Peer, offsetID, limit int) ([]*model.Message, bool, error) {
	if peer != nil {
		f.archivePeer = peer.Key
	}
	f.archiveOffset = offsetID
	return f.archiveStories, true, f.archiveErr
}

func (f *fakeService) DeleteStories(peer *model.Peer, ids []int) error {
	if peer != nil {
		f.deletedStoriesPeer = peer.Key
	}
	f.deletedStoryIDs = append([]int(nil), ids...)
	return f.deleteStoriesErr
}

func (f *fakeService) LoadPeerStories(peer *model.Peer) ([]*model.Message, error) {
	if peer != nil {
		f.peerStoriesPeer = peer.Key
	}
	return f.peerStories, f.peerStoriesErr
}

func (f *fakeService) LoadStory(peer *model.Peer, storyID int) (*model.Message, error) {
	if peer != nil {
		f.storyPeer = peer.Key
	}
	f.storyID = storyID
	return f.storyMsg, f.storyErr
}

func (f *fakeService) JoinPeer(peer *model.Peer) error {
	f.joinedPeer = peer
	return f.joinPeerErr
}

func (f *fakeService) CheckInvite(hash string) (*model.PeerPreview, error) {
	f.inviteHash = hash
	return f.invitePreview, f.invitePreviewErr
}

func (f *fakeService) JoinInvite(hash string) (*model.Peer, error) {
	f.inviteHash = hash
	return f.invitedPeer, f.joinInviteErr
}

func (f *fakeService) ExportInviteLink(peer *model.Peer) (string, error) {
	return f.exportedInvite, f.exportInviteErr
}

func (f *fakeService) LoadSharedMedia(_ *model.Peer, filter model.SearchFilter, offsetID int) ([]*model.Message, bool, error) {
	f.sharedMediaFilter = filter
	f.sharedMediaOffset = offsetID
	return f.sharedMedia, f.sharedMediaDone, f.sharedMediaErr
}

func (f *fakeService) LoadInviteLinks(_ *model.Peer, allAdmins bool) ([]model.ExportedInvite, error) {
	f.inviteAllAdmins = allAdmins
	return f.inviteLinks, f.inviteListErr
}

func (f *fakeService) CreateInviteLink(_ *model.Peer, title string, limit int, expire time.Time, requestNeeded bool) (model.ExportedInvite, error) {
	f.inviteCreateTitle, f.inviteCreateLimit, f.inviteCreateExpire, f.inviteCreateRequest = title, limit, expire, requestNeeded
	return f.createdInvite, f.inviteCreateErr
}

func (f *fakeService) EditInviteLink(_ *model.Peer, link, title string, limit int, revoke bool) (model.ExportedInvite, error) {
	f.inviteEditLink, f.inviteEditTitle, f.inviteEditLimit, f.inviteEditRevoke = link, title, limit, revoke
	return f.editedInvite, f.inviteEditErr
}

func (f *fakeService) DeleteInviteLink(_ *model.Peer, link string) error {
	f.deletedInviteLink = link
	return f.inviteDeleteErr
}

func (f *fakeService) InstallStickerPack(shortName string) error {
	f.installedPack = shortName
	return f.installPackErr
}

func (f *fakeService) UninstallStickerSet(set model.StickerSet) error {
	f.uninstalledSet = set
	return f.uninstallSetErr
}

func (f *fakeService) AvatarLocation(*model.Peer) (model.MediaLocation, bool) {
	return model.MediaLocation{}, false
}

func (f *fakeService) LoadThemes() { f.themeLoads++ }

func (f *fakeService) Accounts() []model.Account { return f.accounts }

func (f *fakeService) SwitchAccount(id int64) error {
	if f.switchErr != nil {
		return f.switchErr
	}
	f.switchedAccount = id
	for i := range f.accounts {
		f.accounts[i].Active = f.accounts[i].ID == id
	}
	return nil
}

func (f *fakeService) AddAccount() error {
	f.addAccountCalls++
	return nil
}

func (f *fakeService) SessionLocked() bool { return f.locked }

func (f *fakeService) SessionPasscodeEnabled() bool { return f.passcodeEnabled }

func (f *fakeService) UnlockSession(passcode string) error {
	if f.unlockErr != nil {
		return f.unlockErr
	}
	f.unlockedPass, f.locked, f.passcodeEnabled = passcode, false, true
	return nil
}

func (f *fakeService) SetSessionPasscode(current, next string) error {
	if f.passcodeErr != nil {
		return f.passcodeErr
	}
	f.passcodeCurrent, f.passcodeNext = current, next
	f.passcodeEnabled = next != ""
	return nil
}

func (f *fakeService) SetProxyMode(mode string) { f.proxyMode = mode }

func (f *fakeService) SetPACProxy(source string) error {
	f.proxyMode = "pac"
	f.pacSource = source
	return f.pacErr
}

func (f *fakeService) SetMTProxy(host string, port int, secret string) error {
	f.proxyMode = "mtproxy"
	f.mtHost, f.mtPort, f.mtSecret = host, port, secret
	return f.mtErr
}

func (f *fakeService) TestConnection() { f.connectionTests++ }

func (f *fakeService) SetManualProxy(scheme, host string, port int, username, password string) error {
	f.proxyMode = "manual"
	f.manualScheme = scheme
	f.manualHost = host
	f.manualPort = port
	f.manualUser = username
	f.manualPass = password
	return f.manualErr
}

func (f *fakeService) ProxyStatus() (string, string, bool) {
	return f.proxyMode, "", false
}

func (f *fakeService) DetectSystemProxy() (string, bool) {
	return "socks5://127.0.0.1:7899", true
}

func (f *fakeService) IsReady() bool { return f.ready }

func (f *fakeService) Self() *model.Peer {
	return f.self
}
