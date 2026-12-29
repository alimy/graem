package appui

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
	"github.com/alimy/graem/internal/theme"
	"github.com/alimy/graem/third_party/tlottie"
)

type searchTarget struct {
	peer  model.PeerKey
	topic int
	id    int
}

type chatSearch struct {
	peer  model.PeerKey
	query string
}

type forwardedMessage struct {
	to   model.PeerKey
	from model.PeerKey
	ids  []int
}

type fakeService struct {
	ready                 bool
	self                  *model.Peer
	qrStarted             bool
	resendCodes           int
	phone                 string
	code                  string
	password              string
	first                 string
	last                  string
	sent                  []string
	files                 []string
	historyLoads          []model.PeerKey
	fullPeerLoads         []model.PeerKey
	historyTopics         []int
	historyAt             []searchTarget
	topicLoads            []model.PeerKey
	createdTopicPeer      model.PeerKey
	createdTopicTitle     string
	sentTopics            []int
	searches              []string
	searchFilters         []model.SearchFilter
	searchOptions         []model.SearchOptions
	chatSearchOptions     []model.SearchOptions
	searchesMore          []string
	chatSearches          []chatSearch
	chatSearchesMore      []chatSearch
	forwards              []forwardedMessage
	profileFirst          string
	profileLast           string
	profileBio            string
	profileUsername       string
	blockedPeer           model.PeerKey
	blockedValue          bool
	blockCalls            int
	loadBlockedCalls      int
	checkedUsername       string
	usernameTaken         bool
	usernameCheckErr      error
	profilePhoto          string
	scheduledText         string
	scheduledWhen         time.Time
	scheduledReply        int
	scheduledRepeat       int
	editedScheduledID     int
	editedScheduledText   string
	editedScheduledWhen   time.Time
	editedScheduledRepeat int
	scheduledLoads        []model.PeerKey
	deletedScheduled      []int
	sentScheduled         []int
	editedPeer            model.PeerKey
	reactionPeer          model.PeerKey
	reactionMsgID         int
	reactionEmoji         string
	reactionDocID         int64
	readReactionPeer      model.PeerKey
	readReactionTopic     int
	emojiIDs              []int64
	emojiDocs             []model.Sticker
	emojiErr              error
	reactionUsers         []model.ReactionUser
	reactionErr           error
	reactionUsersPeer     *model.Peer
	reactionUsersMsgID    int
	votePeer              model.PeerKey
	voteMsgID             int
	voteOptions           [][]byte
	editedTitle           string
	editedAbout           string
	peerPhotoPath         string
	resolvedUsername      string
	resolvedMessage       int
	memberLoads           []model.PeerKey
	removedMember         model.PeerKey
	removedFrom           model.PeerKey
	joinLoads             []model.PeerKey
	resolvedJoinUser      model.PeerKey
	resolvedJoinOK        bool
	contactPhone          string
	contactFirst          string
	contactLast           string
	contactNote           string
	contactSaved          bool
	promotedPeer          model.PeerKey
	promotedMember        model.PeerKey
	promotedRights        model.AdminRights
	promotedRank          string
	demotedPeer           model.PeerKey
	demotedMember         model.PeerKey
	deletedContact        model.PeerKey
	archivedPeer          model.PeerKey
	archived              bool
	unreadPeer            model.PeerKey
	unreadState           bool
	notifyPeer            model.PeerKey
	notifySettings        []model.NotifySettings
	locationPeer          model.PeerKey
	locationLat           float64
	locationLon           float64
	locationTitle         string
	locationAddress       string
	locationCaption       string
	locationReply         int
	locationTopic         int
	contactSendPeer       model.PeerKey
	contactSendContact    model.PeerKey
	contactSendCaption    string
	contactSendReply      int
	contactSendTopic      int
	pollPeer              model.PeerKey
	pollDraft             model.PollDraft
	pollReply             int
	pollTopic             int
	todoPeer              model.PeerKey
	todoDraft             model.TodoDraft
	todoReply             int
	todoTopic             int
	todoToggleMsg         int
	todoToggleIDs         []int
	todoToggleDone        bool
	folderLoads           []int
	deletedFolder         int
	renamedFolderID       int
	renamedTitle          string
	renamedEmoji          string
	createdFolderTitle    string
	createdFolderEmoji    string
	createdFolderPeers    []model.PeerKey
	folderOrder           []int
	folderColorID         int
	folderColor           int
	proxyMode             string
	connectionTests       int
	locked                bool
	unlockErr             error
	unlockedPass          string
	passcodeEnabled       bool
	passcodeErr           error
	passcodeCurrent       string
	passcodeNext          string
	accounts              []model.Account
	themes                []model.CloudTheme
	themeLoads            int
	switchedAccount       int64
	addAccountCalls       int
	switchErr             error
	manualScheme          string
	manualHost            string
	manualPort            int
	manualUser            string
	manualPass            string
	manualErr             error
	pacSource             string
	pacErr                error
	mtHost                string
	mtPort                int
	mtSecret              string
	mtErr                 error
	download              []byte
	streamOffset          int64
	downloadHold          bool
	exportMessages        []*model.Message
	exportPeers           []*model.Peer
	exportErr             error
	inlineResults         *model.InlineResults
	inlineErr             error
	inlineUser            string
	inlineText            string
	inlineSentQuery       int64
	inlineSentResult      string
	stickerSets           []model.StickerSet
	stickerSetDocs        map[int64][]model.Sticker
	stickerErr            error
	stickerSearchQuery    string
	stickerSearchResults  []model.Sticker
	stickerSearchErr      error
	sentSticker           model.Sticker
	savedGifs             []model.Sticker
	savedGifsErr          error
	sentGif               model.Sticker
	removedGif            model.Sticker
	removeGifErr          error
	privacySettings       []model.PrivacySetting
	privacyErr            error
	privacySetKey         string
	privacySetValue       string
	privacyAllow          []model.PrivacyUser
	privacyDisallow       []model.PrivacyUser
	privacySetErr         error
	authorizations        []model.Authorization
	authErr               error
	terminatedHash        int64
	terminateErr          error
	terminatedOthers      int
	terminateOthersErr    error
	twoStepState          model.TwoStepState
	twoStepStateErr       error
	twoStepCurrent        string
	twoStepNew            string
	twoStepHint           string
	twoStepUpdateErr      error
	peerPreview           *model.PeerPreview
	peerPreviewErr        error
	storyMsg              *model.Message
	storyErr              error
	storyPeer             model.PeerKey
	storyID               int
	joinedPeer            *model.Peer
	joinPeerErr           error
	invitePreview         *model.PeerPreview
	invitePreviewErr      error
	inviteHash            string
	invitedPeer           *model.Peer
	joinInviteErr         error
	exportedInvite        string
	exportInviteErr       error
	sharedMedia           []*model.Message
	sharedMediaDone       bool
	sharedMediaErr        error
	sharedMediaFilter     model.SearchFilter
	sharedMediaOffset     int
	inviteLinks           []model.ExportedInvite
	inviteListErr         error
	createdInvite         model.ExportedInvite
	inviteCreateErr       error
	inviteCreateTitle     string
	inviteCreateLimit     int
	inviteCreateExpire    time.Time
	inviteCreateRequest   bool
	inviteAllAdmins       bool
	editedInvite          model.ExportedInvite
	inviteEditErr         error
	inviteEditLink        string
	inviteEditTitle       string
	inviteEditLimit       int
	inviteEditRevoke      bool
	deletedInviteLink     string
	inviteDeleteErr       error
	uninstalledSet        model.StickerSet
	uninstallSetErr       error
	replacedMedia         *scheduledMediaReplacement
	translatedPeer        *model.Peer
	translatedMsgID       int
	translatedLang        string
	translation           string
	translationErr        error
}

type scheduledMediaReplacement struct {
	id      int
	path    string
	caption string
	date    time.Time
	repeat  int
}

func (f *fakeService) StartQR()                        { f.qrStarted = true }
func (f *fakeService) UsePhone()                       {}
func (f *fakeService) SendCode(phone string)           { f.phone = phone }
func (f *fakeService) ResendCode()                     { f.resendCodes++ }
func (f *fakeService) SubmitCode(code string)          { f.code = code }
func (f *fakeService) SubmitPassword(password string)  { f.password = password }
func (f *fakeService) SubmitSignUp(first, last string) { f.first, f.last = first, last }
func (f *fakeService) Logout()                         {}
func (f *fakeService) LoadDialogs()                    {}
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

func (f *fakeService) CreateTopic(p *model.Peer, title string) {
	if p != nil {
		f.createdTopicPeer, f.createdTopicTitle = p.Key, title
	}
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
	return int64(len(f.sent) + 100)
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

func (f *fakeService) SendFile(*model.Peer, string, string, int, int) {
	f.files = append(f.files, "file")
}
func (f *fakeService) EditMessage(*model.Peer, int, string) {}
func (f *fakeService) UpdateProfile(first, last, bio string) {
	f.profileFirst, f.profileLast, f.profileBio = first, last, bio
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

func (f *fakeService) RenameFolder(folderID int, title, emoticon string) {
	f.renamedFolderID, f.renamedTitle, f.renamedEmoji = folderID, title, emoticon
}

func (f *fakeService) SetFolderColor(folderID, color int) {
	f.folderColorID, f.folderColor = folderID, color
}

func (f *fakeService) ReorderFolders(ids []int) {
	f.folderOrder = append([]int(nil), ids...)
}

func (f *fakeService) CreateFolder(title, emoticon string, peers []*model.Peer) {
	f.createdFolderTitle, f.createdFolderEmoji = title, emoticon
	f.createdFolderPeers = nil
	for _, peer := range peers {
		if peer != nil {
			f.createdFolderPeers = append(f.createdFolderPeers, peer.Key)
		}
	}
}

func (f *fakeService) ForwardMessages(to, from *model.Peer, ids []int) {
	if to == nil || from == nil {
		return
	}
	f.forwards = append(f.forwards, forwardedMessage{to: to.Key, from: from.Key, ids: append([]int(nil), ids...)})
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
func (f *fakeService) PinDialog(*model.Peer, bool)  {}
func (f *fakeService) DeleteChat(*model.Peer, bool) {}
func (f *fakeService) ClearHistory(*model.Peer)     {}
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

func (f *fakeService) SendInlineResult(peer *model.Peer, queryID int64, resultID string, replyTo, topicID int) int64 {
	f.inlineSentQuery, f.inlineSentResult = queryID, resultID
	return 1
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
	f.stickerSearchQuery = query
	return f.stickerSearchResults, f.stickerSearchErr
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

func (f *fakeService) UninstallStickerSet(set model.StickerSet) error {
	f.uninstalledSet = set
	return f.uninstallSetErr
}

func (f *fakeService) AvatarLocation(*model.Peer) (model.MediaLocation, bool) {
	return model.MediaLocation{}, false
}
func (f *fakeService) LoadThemes()               { f.themeLoads++ }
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
func (f *fakeService) SessionLocked() bool          { return f.locked }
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

func testPaths() config.Paths {
	return config.Paths{
		ConfigDir:   "/tmp/graem-test",
		DataDir:     "/tmp/graem-test",
		CacheDir:    "/tmp/graem-test-cache",
		ConfigFile:  "/tmp/graem-test/config.json",
		SessionFile: "/tmp/graem-test/session.json",
		LogDir:      "/tmp/graem-test/logs",
		LogFile:     "/tmp/graem-test/logs/graem.log",
		MediaDir:    "/tmp/graem-test-cache/media",
	}
}

func newTestApp(cfg *config.Config, svc *fakeService, hooks Hooks) *App {
	return New(cfg, testPaths(), svc, hooks)
}

func TestConfigPageAndRetry(t *testing.T) {
	cfg := config.Default()
	svc := &fakeService{ready: true}
	reloaded := false
	a := newTestApp(&cfg, svc, Hooks{
		ReloadConfig: func() error {
			reloaded = true
			cfg.APIID = 123
			cfg.APIHash = "hash"
			return nil
		},
	})
	tt := ui.NewTester(a.View, 900, 600)
	if !tt.HasText("Telegram API credentials required") {
		t.Fatalf("config page not shown: %v", tt.Texts())
	}
	if err := tt.Click("Retry"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !reloaded {
		t.Fatal("reload hook not called")
	}
	if !tt.HasText("Welcome to Græm") {
		t.Fatalf("welcome not shown after retry: %v", tt.Texts())
	}
}

func TestAuthCodeEmailAndResendTimer(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: false}
	a := newTestApp(&cfg, svc, Hooks{})
	a.OnAuth(graemtg.AuthState{
		Step: graemtg.StepCode, Phone: "+15551234567",
		CodeType: "email", CodeLength: 6, EmailPattern: "a***@example.com", ResendIn: 60,
	})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("We've sent the code to your email a***@example.com.") {
		t.Fatalf("email hint missing: %v", tt.Texts())
	}
	contains := func(want string) bool {
		for _, text := range tt.Texts() {
			if strings.Contains(text, want) {
				return true
			}
		}
		return false
	}
	if !contains("Resend code in") {
		t.Fatalf("resend timer missing: %v", tt.Texts())
	}
	tt.Advance(61 * time.Second)
	if !tt.HasText("Resend code") {
		t.Fatalf("resend link missing: %v", tt.Texts())
	}
	if err := tt.Click("Resend code"); err != nil {
		t.Fatal(err)
	}
	if svc.resendCodes != 1 {
		t.Fatalf("resend calls = %d", svc.resendCodes)
	}
	if !contains("Resend code in") {
		t.Fatalf("resend timer did not restart: %v", tt.Texts())
	}
}

func TestAuthPhoneAndQR(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.authForm.phone.Set("+15551234567")
	a.OnAuth(graemtg.AuthState{Step: graemtg.StepPhone})
	tt := ui.NewTester(a.View, 900, 600)
	if !tt.HasText("Your phone") {
		t.Fatalf("phone step not shown: %v", tt.Texts())
	}
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.phone != "+15551234567" {
		t.Fatalf("phone sent = %q", svc.phone)
	}

	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	a.OnQRToken(graemtg.QRToken{Image: img, Expires: time.Now().Add(time.Minute)})
	a.OnAuth(graemtg.AuthState{Step: graemtg.StepQR})
	tt.Frame()
	if !tt.HasText("Log in to Telegram by QR Code") {
		t.Fatalf("QR step not shown: %v", tt.Texts())
	}
	if tt.Image() == nil {
		t.Fatal("no rendered image")
	}
}

func TestMainChatRendersMessages(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true, Sig: ui.NewSignal(0)}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	dialog := model.NewDialog(alice)
	dialog.LastText = "Hello there"
	dialog.LastDate = time.Now()
	dialog.TopMessageID = 2
	dialog.ReadInboxMaxID = 2
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{dialog}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	m1 := model.NewMessage()
	m1.ID = 1
	m1.Peer = alice.Key
	m1.From = alice.Key
	m1.Date = time.Now().Add(-time.Minute)
	m1.Text = "Hello there"
	m2 := model.NewMessage()
	m2.ID = 2
	m2.Peer = alice.Key
	m2.From = self.Key
	m2.Out = true
	m2.State = model.StateRead
	m2.Date = time.Now()
	m2.Text = "Hi Alice"
	a.OnHistory(alice.Key, 0, []*model.Message{m1, m2}, true, false)
	tt := ui.NewTester(a.View, 1000, 700)
	if !tt.HasText("Alice") {
		t.Fatalf("chat list row missing: %v", tt.Texts())
	}
	if !tt.HasText("Hello there") || !tt.HasText("Hi Alice") {
		t.Fatalf("messages missing: %v", tt.Texts())
	}
	if err := tt.Focus("Message field"); err != nil {
		t.Fatalf("focus composer: %v", err)
	}
	tt.Type("New message")
	t.Logf("draft after type = %q focused=%v", a.draft.Peek(), tt.Focused("Message field"))
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	t.Logf("draft after enter = %q sent=%v", a.draft.Peek(), svc.sent)
	if len(svc.sent) != 1 || svc.sent[0] != "New message" {
		t.Fatalf("sent = %v", svc.sent)
	}
}

func TestThemeAndSettings(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	saved := 0
	a := newTestApp(&cfg, svc, Hooks{SaveConfig: func() error { saved++; return nil }})
	tt := ui.NewTester(a.View, 1000, 700)
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.OpenSettings()
	tt.Frame()
	if !tt.HasText("Settings") {
		t.Fatalf("settings not shown: %v", tt.Texts())
	}
	a.SetThemeMode("dark")
	tt.Frame()
	if cfg.Theme != "dark" || saved == 0 {
		t.Fatalf("theme = %q saved = %d", cfg.Theme, saved)
	}
}

func TestChatSelectionLoadsHistory(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	d := model.NewDialog(alice)
	d.LastText = "Hello"
	d.LastDate = time.Now()
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{d}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.ready.Set(true)
	a.screen.Set(ScreenMain)
	tt := ui.NewTester(a.View, 800, 600)
	if err := tt.Click("Alice"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if a.selected.Peek() != string(alice.Key) {
		t.Fatalf("selected = %q", a.selected.Peek())
	}
	if len(svc.historyLoads) == 0 || svc.historyLoads[0] != alice.Key {
		t.Fatalf("history loads = %v", svc.historyLoads)
	}
}

func TestProxySettingsDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, proxyMode: "system"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.settingsPage.Set("advanced")
	a.OpenSettings()
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("Connection type") {
		t.Fatalf("connection type row missing: %v", tt.Texts())
	}
	if err := tt.Click("Connection type"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Proxy settings") {
		t.Fatalf("proxy dialog missing: %v", tt.Texts())
	}
	if err := tt.Click("Disable proxy"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.proxyMode != "disabled" {
		t.Fatalf("service proxy mode = %q", svc.proxyMode)
	}
}

type blockingCacheStore struct {
	*fakeStore
	release chan struct{}
}

func (s *blockingCacheStore) CachedMessages(peer model.PeerKey, limit int) ([]*model.Message, bool) {
	<-s.release
	return s.fakeStore.CachedMessages(peer, limit)
}

type fakeStore struct {
	cached      map[model.PeerKey][]*model.Message
	stickerSets []model.StickerSet
	stickerDocs map[int64][]model.Sticker
	emojiDocs   map[int64]model.Sticker
	topics      map[model.PeerKey][]model.Topic
	notes       map[model.PeerKey]string
	loaded      []model.PeerKey
	saved       int
	deleted     int
	dbSize      int64
}

func (f *fakeStore) DatabaseSize() int64 { return f.dbSize }

func (f *fakeStore) CompactDatabase() error { return nil }

func (f *fakeStore) PersistPeers([]*model.Peer)    {}
func (f *fakeStore) PersistFolders([]model.Folder) {}
func (f *fakeStore) PersistNote(peer model.PeerKey, note string) {
	if f.notes == nil {
		f.notes = map[model.PeerKey]string{}
	}
	f.notes[peer] = note
}

func (f *fakeStore) PersistTopics(peer model.PeerKey, topics []model.Topic) {
	if f.topics == nil {
		f.topics = map[model.PeerKey][]model.Topic{}
	}
	f.topics[peer] = append([]model.Topic(nil), topics...)
}

func (f *fakeStore) CachedTopics(peer model.PeerKey) ([]model.Topic, bool) {
	topics, ok := f.topics[peer]
	return topics, ok
}
func (f *fakeStore) PersistContacts([]*model.Peer, bool)                     {}
func (f *fakeStore) PersistDialogs([]*model.Dialog)                          { f.saved++ }
func (f *fakeStore) PersistDialog(*model.Dialog)                             { f.saved++ }
func (f *fakeStore) PersistDraft(model.PeerKey, string, []model.Entity, int) {}
func (f *fakeStore) PersistMessages(model.PeerKey, []*model.Message)         { f.saved++ }
func (f *fakeStore) PersistDeleteMessages(model.PeerKey, []int)              { f.deleted++ }
func (f *fakeStore) PersistClearHistory(model.PeerKey)                       {}
func (f *fakeStore) PersistDeleteChat(model.PeerKey)                         {}
func (f *fakeStore) PersistStickerSets(sets []model.StickerSet)              { f.stickerSets = sets }

func (f *fakeStore) PersistStickerSet(set model.StickerSet, stickers []model.Sticker) {
	if f.stickerDocs == nil {
		f.stickerDocs = map[int64][]model.Sticker{}
	}
	f.stickerDocs[set.ID] = stickers
}

func (f *fakeStore) CachedStickerSets() ([]model.StickerSet, bool) {
	return f.stickerSets, len(f.stickerSets) > 0
}

func (f *fakeStore) CachedStickerSet(setID int64) ([]model.Sticker, bool) {
	stickers, ok := f.stickerDocs[setID]
	return stickers, ok
}

func (f *fakeStore) PersistCustomEmoji(docs []model.Sticker) {
	if f.emojiDocs == nil {
		f.emojiDocs = map[int64]model.Sticker{}
	}
	for _, doc := range docs {
		f.emojiDocs[doc.DocumentID] = doc
	}
}

func (f *fakeStore) CachedCustomEmoji(ids []int64) ([]model.Sticker, bool) {
	out := make([]model.Sticker, 0, len(ids))
	for _, id := range ids {
		if doc, ok := f.emojiDocs[id]; ok {
			out = append(out, doc)
		}
	}
	return out, len(out) > 0
}

func (f *fakeStore) CachedMessages(peer model.PeerKey, limit int) ([]*model.Message, bool) {
	f.loaded = append(f.loaded, peer)
	msgs, ok := f.cached[peer]
	return msgs, ok
}

func TestCachedMessagesShownWhenOpeningChat(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	d := model.NewDialog(alice)
	d.LastText = "cached"
	d.LastDate = time.Now()
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "cached message"
	st := &fakeStore{cached: map[model.PeerKey][]*model.Message{alice.Key: {m}}}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{Store: st})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{d}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(alice)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 800, 600)
	for i := 0; i < 200 && !tt.HasText("cached message"); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if len(st.loaded) == 0 || st.loaded[0] != alice.Key {
		t.Fatalf("cached load = %v", st.loaded)
	}
	if !tt.HasText("cached message") {
		t.Fatalf("cached message missing: %v", tt.Texts())
	}
}

func TestCachedMessagesReadDoesNotBlockChatOpen(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", Sig: ui.NewSignal(0)}
	d := model.NewDialog(alice)
	d.LastText = "cached"
	d.LastDate = time.Now()
	m := model.NewMessage()
	m.ID = 6
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "slow cached message"
	base := &fakeStore{cached: map[model.PeerKey][]*model.Message{alice.Key: {m}}}
	st := &blockingCacheStore{fakeStore: base, release: make(chan struct{})}
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{Store: st})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{d}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(alice)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	start := time.Now()
	a.openChat(alice.Key)
	if elapsed := time.Since(start); elapsed > 100*time.Millisecond {
		t.Fatalf("opening a chat blocked on cached messages for %s", elapsed)
	}
	close(st.release)
	for i := 0; i < 200 && !tt.HasText("slow cached message"); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !tt.HasText("slow cached message") {
		t.Fatalf("cached message missing after load: %v", tt.Texts())
	}
}

func TestOfflineCachedAccountShowsChats(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Kin", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	d := model.NewDialog(alice)
	d.LastText = "cached preview"
	d.LastDate = time.Now()
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{Store: &fakeStore{}})
	a.OnCached(self, []*model.Peer{self, alice}, []*model.Dialog{d})
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if a.reg.Self == nil || a.reg.Self.ID != 7 {
		t.Fatalf("self not applied")
	}
	if a.connected.Get() {
		t.Fatalf("offline cache marked connected")
	}
	if !tt.HasText("Alice") || !tt.HasText("cached preview") || !tt.HasText(i18n.T("auth.connecting")) {
		t.Fatalf("offline cache missing: %v", tt.Texts())
	}
	a.OnReady(self)
	tt.Frame()
	if !a.connected.Get() {
		t.Fatalf("network ready did not connect")
	}
	if tt.HasText(i18n.T("auth.connecting")) {
		t.Fatalf("connecting banner still visible")
	}
}

func TestReconnectReloadsOfflineHistory(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Kin", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	d := model.NewDialog(alice)
	d.LastDate = time.Now()
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{Store: &fakeStore{}})
	a.OnCached(self, []*model.Peer{self, alice}, []*model.Dialog{d})
	a.selected.Set(string(alice.Key))
	a.openChat(alice.Key)
	if len(svc.historyLoads) != 1 {
		t.Fatalf("offline load = %v", svc.historyLoads)
	}
	a.OnReady(self)
	if len(svc.historyLoads) != 2 {
		t.Fatalf("reconnect did not reload: %v", svc.historyLoads)
	}
}

func TestManualProxyFormSavesSettings(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	cfg.ProxyScheme = "socks5"
	cfg.ProxyHost = "127.0.0.1"
	cfg.ProxyPort = 7899
	svc := &fakeService{ready: true, proxyMode: "system"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.settingsPage.Set("advanced")
	a.OpenSettings()
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Connection type"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Manual proxy"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("SOCKS5") || !tt.HasText("HTTP") || !tt.HasText("Host") || !tt.HasText("Port") {
		t.Fatalf("manual form missing: %v", tt.Texts())
	}
	a.proxyPort.Set("70000")
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.manualHost != "" || !tt.HasText(i18n.T("proxy.invalidPort")) {
		t.Fatalf("invalid port was saved: %+v", svc)
	}
	a.proxyScheme.Set("http")
	a.proxyHost.Set("proxy.example")
	a.proxyPort.Set("8081")
	a.proxyUser.Set("user")
	a.proxyPass.Set("secret")
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.manualScheme != "http" || svc.manualHost != "proxy.example" || svc.manualPort != 8081 || svc.manualUser != "user" || svc.manualPass != "secret" {
		t.Fatalf("manual proxy = %+v", svc)
	}
	if a.proxyMode.Peek() != "manual" || a.proxyOpen.Peek() {
		t.Fatalf("mode = %q open = %v", a.proxyMode.Peek(), a.proxyOpen.Peek())
	}
}

func TestPhotoViewerNavigationAndZoom(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Kin", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	photo := func(id int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now()
		m.Media = model.Media{
			Kind:     model.MediaPhoto,
			Width:    800,
			Height:   600,
			Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1},
		}
		return m
	}
	m1, m2 := photo(1), photo(2)
	a.OnHistory(alice.Key, 0, []*model.Message{m1, m2}, true, false)
	a.openPhoto(m2)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if !a.viewerOpen.Peek() || a.viewerIndex.Peek() != 1 || a.viewerCount.Peek() != 2 {
		t.Fatalf("viewer state = open %v index %d count %d", a.viewerOpen.Peek(), a.viewerIndex.Peek(), a.viewerCount.Peek())
	}
	if !tt.HasText("Alice") || !tt.HasText("2 / 2") {
		t.Fatalf("viewer header missing: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if a.viewerIndex.Peek() != 0 || !tt.HasText("1 / 2") {
		t.Fatalf("previous photo failed: index %d", a.viewerIndex.Peek())
	}
	if err := tt.Click("Zoom in"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.viewerZoom.Peek() <= 1 || !tt.HasText("150%") {
		t.Fatalf("zoom = %v", a.viewerZoom.Peek())
	}
	if err := tt.Click("Close photo"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.viewerOpen.Peek() {
		t.Fatal("viewer still open")
	}
	a.openPhoto(m1)
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.viewerOpen.Peek() {
		t.Fatal("Escape did not close the viewer")
	}
}

func TestPhotoMessageOpensViewer(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Kin", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Media = model.Media{Kind: model.MediaPhoto, Width: 800, Height: 600, Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 5, AccessHash: 1}}
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if err := tt.Click("Photo"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.viewerOpen.Peek() || a.viewerIndex.Peek() != 0 {
		t.Fatalf("photo click did not open viewer: %v %d", a.viewerOpen.Peek(), a.viewerIndex.Peek())
	}
}

func TestMessageTTLBadge(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Kin", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "ephemeral message"
	m.TTLPeriod = 3600
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if _, ok := tt.Find("Auto-delete timer"); !ok {
		t.Fatalf("ttl badge missing: %v", tt.Texts())
	}
}

func TestSpoilerPhotoRevealsBeforeOpeningViewer(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Kin", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Media = model.Media{
		Kind: model.MediaPhoto, Width: 800, Height: 600, Spoiler: true,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 5, AccessHash: 1},
	}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if _, ok := tt.Find("Spoiler"); !ok {
		t.Fatalf("spoiler label missing: %v", tt.Texts())
	}
	if err := tt.Click("Spoiler"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !m.MediaRevealed || a.viewerOpen.Peek() {
		t.Fatalf("after reveal: revealed=%v viewer=%v", m.MediaRevealed, a.viewerOpen.Peek())
	}
	if err := tt.Click("Photo"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.viewerOpen.Peek() {
		t.Fatal("revealed photo click did not open viewer")
	}
}

func TestAlbumSpoilerRevealsSingleCell(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Kin", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	photo := func(id int, spoiler bool) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now().Add(time.Duration(id) * time.Second)
		m.GroupedID = 66
		m.Media = model.Media{
			Kind: model.MediaPhoto, Width: 320, Height: 240, Spoiler: spoiler,
			Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1},
		}
		return m
	}
	first, second := photo(1, true), photo(2, false)
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{first, second}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	if err := tt.Click("Spoiler"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !first.MediaRevealed || second.MediaRevealed || a.viewerOpen.Peek() {
		t.Fatalf("album reveal: first=%v second=%v viewer=%v", first.MediaRevealed, second.MediaRevealed, a.viewerOpen.Peek())
	}
}

func TestPhotoViewerStaysWithinAlbum(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	a.reg.UpsertPeer(alice)
	photo := func(id int, grouped int64) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now()
		m.GroupedID = grouped
		m.Media = model.Media{Kind: model.MediaPhoto, Width: 800, Height: 600, Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1}}
		return m
	}
	album1, album2 := photo(1, 99), photo(2, 99)
	standalone := photo(3, 0)
	a.OnHistory(alice.Key, 0, []*model.Message{album1, album2, standalone}, true, false)
	a.openPhoto(album2)
	if a.viewerCount.Peek() != 2 || a.viewerPhotos[0] != album1 || a.viewerPhotos[1] != album2 {
		t.Fatalf("album photos = %d %+v", a.viewerCount.Peek(), a.viewerPhotos)
	}
	a.viewerPrev()
	if a.viewerMsg.Peek() != album1 {
		t.Fatal("album previous failed")
	}
}

func TestGlobalSearchOpensResultAtMessage(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.searchQuery.Set("hello")
	a.openGlobalSearch()
	tt.Advance(400 * time.Millisecond)
	if len(svc.searches) != 1 || svc.searches[0] != "hello" {
		t.Fatalf("searches = %v", svc.searches)
	}
	m := model.NewMessage()
	m.ID = 42
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "hello search result"
	a.OnSearchResults("hello", searchOptionsAll(), []*model.Message{m}, true, false)
	tt.Frame()
	if !tt.HasText("hello search result") || !tt.HasText("Alice") {
		t.Fatalf("search results missing: %v", tt.Texts())
	}
	if err := tt.Click("hello search result"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.selected.Peek() != string(alice.Key) {
		t.Fatalf("selected = %q", a.selected.Peek())
	}
	if len(svc.historyAt) != 1 || svc.historyAt[0] != (searchTarget{peer: alice.Key, id: 42}) {
		t.Fatalf("historyAt = %+v", svc.historyAt)
	}
	a.OnHistoryAt(alice.Key, 0, []*model.Message{m}, m.ID)
	tt.Advance(100 * time.Millisecond)
	h := a.reg.Histories[alice.Key]
	if h == nil || h.Loading || len(h.Messages) != 1 || h.Messages[0].ID != 42 {
		t.Fatalf("history after jump = %+v", h)
	}
	if h.Primed {
		t.Fatal("jumped history must reload latest on next open")
	}
}

func TestChatSearchScopesToSelectedChat(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	tt := ui.NewTester(a.View, 900, 640)
	a.openChatSearch()
	tt.Frame()
	if a.searchScope.Peek() != "chat" || a.searchPeer != alice.Key {
		t.Fatalf("scope = %q peer = %q", a.searchScope.Peek(), a.searchPeer)
	}
	if !tt.HasText("This chat") || !tt.HasText("Global") {
		t.Fatalf("scope chips missing: %v", tt.Texts())
	}
	a.searchQuery.Set("hello")
	a.searchChanged("hello")
	tt.Advance(400 * time.Millisecond)
	if len(svc.chatSearches) != 1 || svc.chatSearches[0] != (chatSearch{peer: alice.Key, query: "hello"}) {
		t.Fatalf("chat searches = %+v", svc.chatSearches)
	}
	if len(svc.searches) != 0 {
		t.Fatalf("unexpected global searches: %v", svc.searches)
	}
	m := model.NewMessage()
	m.ID = 7
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "hello from this chat"
	a.OnChatSearchResults(alice.Key, "hello", searchOptionsAll(), []*model.Message{m}, true, false)
	tt.Frame()
	if !tt.HasText("hello from this chat") {
		t.Fatalf("chat result missing: %v", tt.Texts())
	}
	other := model.NewMessage()
	other.ID = 9
	other.Peer = alice.Key
	other.From = alice.Key
	other.Date = time.Now()
	other.Text = "stale global result"
	a.OnSearchResults("hello", searchOptionsAll(), []*model.Message{other}, true, false)
	tt.Frame()
	if tt.HasText("stale global result") {
		t.Fatal("global response replaced chat-scoped results")
	}
}

func TestForwardMessagePicker(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice), model.NewDialog(bob)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "forward this"
	tt := ui.NewTester(a.View, 900, 640)
	a.openForward(m)
	tt.Advance(60 * time.Millisecond)
	if !a.forwardOpen.Peek() || !tt.HasText("Forward message") || !tt.HasText("forward this") || !tt.HasText("Bob") {
		t.Fatalf("forward dialog missing: open=%v texts=%v", a.forwardOpen.Peek(), tt.Texts())
	}
	a.query.Set("zzz")
	a.forwardQuery.Set("bo")
	tt.Frame()
	filtered := a.forwardDialogs()
	if len(filtered) != 1 || filtered[0].Peer != bob {
		t.Fatalf("forward filter = %+v", filtered)
	}
	if !tt.HasText("Bob") || tt.HasText("Alice") {
		t.Fatalf("forward filter failed: %v", tt.Texts())
	}
	if err := tt.Click("Bob"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.forwardOpen.Peek() {
		t.Fatal("forward dialog did not close")
	}
	if len(svc.forwards) != 1 {
		t.Fatalf("forwards = %+v", svc.forwards)
	}
	got := svc.forwards[0]
	if got.to != bob.Key || got.from != alice.Key || len(got.ids) != 1 || got.ids[0] != 5 {
		t.Fatalf("forward = %+v", got)
	}
}

func TestMultiSelectForwardAndDelete(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice), model.NewDialog(bob)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	m1 := model.NewMessage()
	m1.ID = 1
	m1.Peer = alice.Key
	m1.From = alice.Key
	m1.Date = time.Now().Add(-time.Minute)
	m1.Text = "Hello one"
	m2 := model.NewMessage()
	m2.ID = 2
	m2.Peer = alice.Key
	m2.From = alice.Key
	m2.Date = time.Now()
	m2.Text = "Hello two"
	a.OnHistory(alice.Key, 0, []*model.Message{m1, m2}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	a.startSelection(alice.Key, 1)
	tt.Frame()
	h := a.reg.Histories[alice.Key]
	if !h.Selecting || !h.Selected[1] || !tt.HasText("1 selected") {
		t.Fatalf("selection not started: %+v texts=%v", h.Selected, tt.Texts())
	}
	rect, ok := tt.Find("Hello one")
	if !ok {
		t.Fatal("message text not found")
	}
	tt.ClickAt(rect.Center())
	tt.Frame()
	if h.Selecting {
		t.Fatal("clicking the only selected message did not leave selection mode")
	}
	a.startSelection(alice.Key, 1)
	a.toggleSelection(alice.Key, 2)
	tt.Frame()
	if len(h.Selected) != 2 || !tt.HasText("2 selected") {
		t.Fatalf("selection = %+v texts=%v", h.Selected, tt.Texts())
	}
	a.forwardSelected(alice.Key)
	tt.Advance(60 * time.Millisecond)
	if !a.forwardOpen.Peek() || !tt.HasText("2 messages") {
		t.Fatalf("selection forward did not open: %v %v", a.forwardOpen.Peek(), tt.Texts())
	}
	a.forwardTo(bob)
	tt.Frame()
	if len(svc.forwards) != 1 || len(svc.forwards[0].ids) != 2 || svc.forwards[0].ids[0] != 1 || svc.forwards[0].ids[1] != 2 {
		t.Fatalf("forwards = %+v", svc.forwards)
	}
	a.OnForwarded(bob.Key)
	tt.Frame()
	if h.Selecting {
		t.Fatal("selection was not cleared after forwarding")
	}
	a.startSelection(alice.Key, 1)
	a.deleteSelectedNow(alice.Key, []int{1})
	tt.Frame()
	if h.MessageByID(1) != nil || h.Selecting {
		t.Fatalf("batch delete failed: selecting=%v messages=%d", h.Selecting, len(h.Messages))
	}
}

func TestGlobalSearchLoadMore(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	m1 := model.NewMessage()
	m1.ID = 2
	m1.Peer = alice.Key
	m1.From = alice.Key
	m1.Date = time.Now()
	m1.Text = "first page result"
	m2 := model.NewMessage()
	m2.ID = 1
	m2.Peer = alice.Key
	m2.From = alice.Key
	m2.Date = time.Now().Add(-time.Hour)
	m2.Text = "second page result"
	tt := ui.NewTester(a.View, 900, 640)
	a.searchQuery.Set("hello")
	a.openGlobalSearch()
	tt.Advance(400 * time.Millisecond)
	a.OnSearchResults("hello", searchOptionsAll(), []*model.Message{m1}, false, false)
	tt.Frame()
	if !tt.HasText("Load more results") {
		t.Fatalf("load more missing: %v", tt.Texts())
	}
	a.loadMoreSearch()
	tt.Frame()
	if len(svc.searchesMore) != 1 || svc.searchesMore[0] != "hello" {
		t.Fatalf("search more = %v", svc.searchesMore)
	}
	a.OnSearchResults("hello", searchOptionsAll(), []*model.Message{m2}, true, true)
	tt.Frame()
	if !tt.HasText("first page result") || !tt.HasText("second page result") {
		t.Fatalf("paged results missing: %v", tt.Texts())
	}
	if tt.HasText("Load more results") {
		t.Fatal("load more still shown after the last page")
	}
}

func TestChatSearchLoadMore(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.narrowChat.Set(true)
	tt := ui.NewTester(a.View, 900, 640)
	a.openChatSearch()
	a.searchQuery.Set("hello")
	a.searchChanged("hello")
	tt.Advance(400 * time.Millisecond)
	m := model.NewMessage()
	m.ID = 2
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "chat page one"
	a.OnChatSearchResults(alice.Key, "hello", searchOptionsAll(), []*model.Message{m}, false, false)
	tt.Frame()
	if !tt.HasText("Load more results") {
		t.Fatalf("chat load more missing: %v", tt.Texts())
	}
	a.loadMoreSearch()
	if len(svc.chatSearchesMore) != 1 || svc.chatSearchesMore[0] != (chatSearch{peer: alice.Key, query: "hello"}) {
		t.Fatalf("chat search more = %+v", svc.chatSearchesMore)
	}
}

func TestProfileEditorSavesNameAndBio(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{
		Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "Old Name",
		FirstName: "Old", LastName: "Name", Bio: "old bio", IsSelf: true,
	}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.openProfileEditor()
	tt.Advance(60 * time.Millisecond)
	if !a.profileOpen.Peek() || !tt.HasText("Edit profile") {
		t.Fatalf("profile dialog missing: %v", tt.Texts())
	}
	if a.profileFirst.Peek() != "Old" || a.profileLast.Peek() != "Name" || a.profileBio.Peek() != "old bio" {
		t.Fatalf("profile fields = %q %q %q", a.profileFirst.Peek(), a.profileLast.Peek(), a.profileBio.Peek())
	}
	a.profileFirst.Set("New")
	a.profileLast.Set("Person")
	a.profileBio.Set("new bio")
	a.profileUsername.Set("new_handle")
	a.saveProfile()
	for i := 0; i < 200 && (a.profileChecking.Peek() || a.profileOpen.Peek()); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.profileOpen.Peek() {
		t.Fatal("profile dialog did not close")
	}
	if svc.checkedUsername != "new_handle" {
		t.Fatalf("checked username = %q", svc.checkedUsername)
	}
	if svc.profileFirst != "New" || svc.profileLast != "Person" || svc.profileBio != "new bio" {
		t.Fatalf("saved profile = %q %q %q", svc.profileFirst, svc.profileLast, svc.profileBio)
	}
	if svc.profileUsername != "new_handle" {
		t.Fatalf("saved username = %q", svc.profileUsername)
	}
	a.openProfileEditor()
	a.profileFirst.Set("   ")
	a.saveProfile()
	tt.Frame()
	if !a.profileOpen.Peek() || a.profileErr.Peek() == "" {
		t.Fatalf("empty first name accepted: open=%v err=%q", a.profileOpen.Peek(), a.profileErr.Peek())
	}
}

func TestSaveProfileRejectsTakenUsername(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{
		Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "Old Name",
		FirstName: "Old", IsSelf: true, Username: "old_name",
	}
	svc := &fakeService{ready: true, self: self, usernameTaken: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openProfileEditor()
	a.profileUsername.Set("taken_name")
	a.saveProfile()
	for i := 0; i < 200 && a.profileChecking.Peek(); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.profileOpen.Peek() || a.profileErr.Peek() != i18n.T("profile.usernameTaken") {
		t.Fatalf("taken username open=%v err=%q", a.profileOpen.Peek(), a.profileErr.Peek())
	}
	if svc.profileUsername != "" {
		t.Fatalf("taken username was sent: %q", svc.profileUsername)
	}
}

func TestOpenChatFromSelectionOnlyOnce(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true, self: &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, IsSelf: true}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.SetDialogs(a.reg.Dialogs)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openChat(alice.Key)
	tt.Frame()
	if len(svc.fullPeerLoads) != 1 || svc.fullPeerLoads[0] != alice.Key {
		t.Fatalf("full peer loads = %v", svc.fullPeerLoads)
	}
	if len(svc.historyLoads) != 1 {
		t.Fatalf("history loads = %v", svc.historyLoads)
	}
}

func TestOpenLinkedDiscussion(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	channel := &model.Peer{
		Key: model.ChannelKey(70), Kind: model.PeerChannel, ID: 70, AccessHash: 71,
		Title: "News", IsChannel: true, LinkedChatID: 80, Sig: ui.NewSignal(0),
	}
	group := &model.Peer{
		Key: model.ChannelKey(80), Kind: model.PeerChannel, ID: 80, AccessHash: 81,
		Title: "News chat", IsGroup: true, Sig: ui.NewSignal(0),
	}
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	a.reg.UpsertPeer(channel)
	a.reg.UpsertPeer(group)
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(group)}
	a.openDiscussion(channel)
	if a.selected.Peek() != string(group.Key) {
		t.Fatalf("selected = %q, want %q", a.selected.Peek(), group.Key)
	}
}

func TestBlockAndUnblockPeer(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, AccessHash: 90, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	a.blockPeerNow(alice, true)
	if svc.blockCalls != 1 || svc.blockedPeer != alice.Key || !svc.blockedValue {
		t.Fatalf("block call = %d %q %v", svc.blockCalls, svc.blockedPeer, svc.blockedValue)
	}
	a.OnPeerBlocked(alice.Key, true)
	if !alice.Blocked {
		t.Fatal("peer not marked blocked")
	}
	a.toggleBlockPeer(alice)
	if svc.blockCalls != 2 || svc.blockedValue {
		t.Fatalf("unblock call = %d %v", svc.blockCalls, svc.blockedValue)
	}
	a.OnPeerBlocked(alice.Key, false)
	if alice.Blocked {
		t.Fatal("peer still blocked")
	}
}

func TestForwardToSavedMessages(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	m := model.NewMessage()
	m.ID = 3
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Text = "save this"
	tt := ui.NewTester(a.View, 900, 640)
	a.openForward(m)
	tt.Advance(60 * time.Millisecond)
	if !tt.HasText("Saved Messages") {
		t.Fatalf("saved messages target missing: %v", tt.Texts())
	}
	if err := tt.Click("Saved Messages"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(svc.forwards) != 1 {
		t.Fatalf("forwards = %+v", svc.forwards)
	}
	if got := svc.forwards[0]; got.to != self.Key || got.from != alice.Key || len(got.ids) != 1 || got.ids[0] != 3 {
		t.Fatalf("saved forward = %+v", got)
	}
}

func TestSearchFilterSwitchesRequest(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.searchQuery.Set("hello")
	a.openGlobalSearch()
	tt.Advance(400 * time.Millisecond)
	if len(svc.searchFilters) != 1 || svc.searchFilters[0] != model.SearchFilterAll {
		t.Fatalf("initial filters = %v", svc.searchFilters)
	}
	if err := tt.Click("Photos"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.searchFilter.Peek() != model.SearchFilterPhotos {
		t.Fatalf("filter = %q", a.searchFilter.Peek())
	}
	if len(svc.searchFilters) != 2 || svc.searchFilters[1] != model.SearchFilterPhotos {
		t.Fatalf("filters after switch = %v", svc.searchFilters)
	}
	photo := model.NewMessage()
	photo.ID = 4
	photo.Peer = alice.Key
	photo.From = alice.Key
	photo.Date = time.Now()
	photo.Media = model.Media{Kind: model.MediaPhoto, Width: 100, Height: 100}
	a.OnSearchResults("hello", searchOptionsAll(), []*model.Message{photo}, true, false)
	tt.Frame()
	if len(a.searchResults.Peek()) != 0 {
		t.Fatal("stale all-filter response was applied to the photo filter")
	}
	a.OnSearchResults("hello", searchOptionsPhotos(), []*model.Message{photo}, true, false)
	tt.Frame()
	if len(a.searchResults.Peek()) != 1 {
		t.Fatalf("photo results = %v", a.searchResults.Peek())
	}
}

func TestAddAndDeleteContact(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", FirstName: "Alice", Phone: "+15550101234"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.openContactEditor(alice)
	tt.Advance(60 * time.Millisecond)
	if !a.contactOpen.Peek() || a.contactPhone.Peek() != "+15550101234" || a.contactFirst.Peek() != "Alice" {
		t.Fatalf("contact form = open=%v phone=%q first=%q", a.contactOpen.Peek(), a.contactPhone.Peek(), a.contactFirst.Peek())
	}
	a.contactPhone.Set("1 (555) 010-9999")
	a.contactFirst.Set("Alice")
	a.contactLast.Set("Cooper")
	a.saveContact()
	tt.Frame()
	if a.contactOpen.Peek() {
		t.Fatal("contact dialog did not close")
	}
	if svc.contactPhone != "+15550109999" || svc.contactFirst != "Alice" || svc.contactLast != "Cooper" {
		t.Fatalf("contact saved = %q %q %q", svc.contactPhone, svc.contactFirst, svc.contactLast)
	}
	a.OnContact(alice.Key, true)
	if !alice.IsContact {
		t.Fatal("contact flag was not set")
	}
	a.deleteContactNow(alice)
	if svc.deletedContact != alice.Key {
		t.Fatalf("deleted contact = %q", svc.deletedContact)
	}
	a.OnContact(alice.Key, false)
	if alice.IsContact {
		t.Fatal("contact flag was not cleared")
	}
	a.openContactEditor(alice)
	a.contactPhone.Set("123")
	a.contactFirst.Set("Alice")
	a.saveContact()
	tt.Frame()
	if !a.contactOpen.Peek() || a.contactErr.Peek() == "" {
		t.Fatalf("invalid phone accepted: open=%v err=%q", a.contactOpen.Peek(), a.contactErr.Peek())
	}
}

func TestCopyMessageLink(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", Username: "alice"}
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	a.reg.UpsertPeer(alice)
	tt := ui.NewTester(a.View, 900, 640)
	m := model.NewMessage()
	m.ID = 5
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	a.selected.Set(string(alice.Key))
	a.copyMessageLink(m)
	tt.Frame()
	if got := tt.Clipboard(); got != "https://t.me/alice/5" {
		t.Fatalf("clipboard = %q", got)
	}
}

func TestAlbumSelectionTogglesAllMessages(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	photo := func(id int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = alice.Key
		m.From = alice.Key
		m.Date = time.Now().Add(time.Duration(id) * time.Second)
		m.GroupedID = 55
		m.Media = model.Media{Kind: model.MediaPhoto, Width: 100, Height: 100, Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: int64(id), AccessHash: 1}}
		return m
	}
	album := []*model.Message{photo(1), photo(2)}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, album, true, false)
	h := a.reg.Histories[alice.Key]
	a.startAlbumSelection(alice.Key, album)
	if !h.Selecting || len(h.SelectedMessages()) != 2 {
		t.Fatalf("album selection = %v", h.Selected)
	}
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("2 selected") {
		t.Fatalf("selection count missing: %v", tt.Texts())
	}
	a.toggleAlbumSelection(alice.Key, album)
	if h.Selecting {
		t.Fatal("album selection did not clear")
	}
}

func TestArchiveFolderSwitchesChatList(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	mainDialog := model.NewDialog(alice)
	archiveDialog := model.NewDialog(bob)
	archiveDialog.FolderID = 1
	a.reg.Dialogs = []*model.Dialog{mainDialog, archiveDialog}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("Alice") || tt.HasText("Bob") {
		t.Fatalf("main folder = %v", tt.Texts())
	}
	a.archiveDialog(mainDialog)
	if svc.archivedPeer != alice.Key || !svc.archived {
		t.Fatalf("archive action = %q %v", svc.archivedPeer, svc.archived)
	}
	a.OnArchived(alice.Key, true)
	tt.Frame()
	if mainDialog.FolderID != 1 || a.selected.Peek() != "" {
		t.Fatalf("archive result = folder %d selected %q", mainDialog.FolderID, a.selected.Peek())
	}
	a.OnArchived(alice.Key, false)
	if mainDialog.FolderID != 0 {
		t.Fatalf("unarchive folder = %d", mainDialog.FolderID)
	}
	a.selected.Set(string(alice.Key))
	if err := tt.Click("Archive"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.selected.Peek() != "" {
		t.Fatalf("selection survived folder switch: %q", a.selected.Peek())
	}
	if !tt.HasText("Bob") || tt.HasText("Alice") {
		t.Fatalf("archive folder = %v", tt.Texts())
	}
	if err := tt.Click("Chats"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Alice") || tt.HasText("Bob") {
		t.Fatalf("main folder after return = %v", tt.Texts())
	}
}

func TestEditContactName(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", FirstName: "Alice", IsContact: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.openContactEditor(alice)
	tt.Advance(60 * time.Millisecond)
	if !a.contactEdit || !tt.HasText("Edit contact") {
		t.Fatalf("edit mode = %v texts=%v", a.contactEdit, tt.Texts())
	}
	a.contactPhone.Set("")
	a.contactFirst.Set("Alicia")
	a.contactLast.Set("Cooper")
	a.saveContact()
	tt.Frame()
	if !svc.contactSaved || svc.contactFirst != "Alicia" || svc.contactLast != "Cooper" || a.contactOpen.Peek() {
		t.Fatalf("saved contact = %v %q %q open=%v", svc.contactSaved, svc.contactFirst, svc.contactLast, a.contactOpen.Peek())
	}
}

func TestCustomFolderFiltersDialogs(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.OnFolders([]model.Folder{{ID: 2, Title: "Work", Emoticon: "💼"}})
	tt.Frame()
	if !tt.HasText("Work") {
		t.Fatalf("folder tab missing: %v", tt.Texts())
	}
	if err := tt.Click("💼 Work"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(svc.folderLoads) != 1 || svc.folderLoads[0] != 2 {
		t.Fatalf("folder loads = %v", svc.folderLoads)
	}
	a.OnFolderDialogs(2, []*model.Dialog{model.NewDialog(bob)}, []*model.Peer{bob})
	tt.Frame()
	if !tt.HasText("Bob") || tt.HasText("Alice") {
		t.Fatalf("custom folder = %v", tt.Texts())
	}
	if err := tt.Click("Chats"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Alice") || tt.HasText("Bob") {
		t.Fatalf("main folder after custom = %v", tt.Texts())
	}
}

func TestUploadProfilePhotoCallsService(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	ui.NewTester(a.View, 900, 640)
	a.uploadProfilePhoto("/tmp/avatar.png")
	if svc.profilePhoto != "/tmp/avatar.png" {
		t.Fatalf("profile photo = %q", svc.profilePhoto)
	}
}

func TestCropSourceRect(t *testing.T) {
	cases := []struct {
		name     string
		w, h     int
		zoom     float64
		pan      ui.Point
		expected image.Rectangle
	}{
		{"wide center", 400, 200, 1, ui.Point{}, image.Rect(100, 0, 300, 200)},
		{"tall center", 200, 400, 1, ui.Point{}, image.Rect(0, 100, 200, 300)},
		{"square full", 200, 200, 1, ui.Point{}, image.Rect(0, 0, 200, 200)},
		{"pan right", 400, 200, 1, ui.Point{X: 1000}, image.Rect(0, 0, 200, 200)},
		{"pan left", 400, 200, 1, ui.Point{X: -1000}, image.Rect(200, 0, 400, 200)},
	}
	for _, tc := range cases {
		got := cropSourceRect(tc.w, tc.h, 320, tc.zoom, tc.pan)
		if got != tc.expected {
			t.Fatalf("%s = %v, want %v", tc.name, got, tc.expected)
		}
	}
}

func TestCropEditorUploadsSquareJPEG(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	src := image.NewRGBA(image.Rect(0, 0, 800, 400))
	for y := 0; y < 400; y++ {
		for x := 0; x < 800; x++ {
			src.Set(x, y, color.RGBA{R: 100, G: 150, B: 200, A: 255})
		}
	}
	path := filepath.Join(t.TempDir(), "avatar.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, src); err != nil {
		t.Fatal(err)
	}
	_ = file.Close()
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openCropEditor(path, "", true)
	for i := 0; i < 200 && (a.cropLoading.Peek() || a.cropBitmap.Peek() == nil); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.cropBitmap.Peek() == nil {
		t.Fatalf("crop preview missing: %q", a.cropErr.Peek())
	}
	a.cropZoom.Set(1.5)
	a.applyCrop()
	for i := 0; i < 200 && svc.profilePhoto == ""; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
		time.Sleep(time.Millisecond)
	}
	if svc.profilePhoto == "" || a.cropOpen.Peek() {
		t.Fatalf("crop upload path=%q open=%v err=%q busy=%v image=%v", svc.profilePhoto, a.cropOpen.Peek(), a.cropErr.Peek(), a.cropBusy.Peek(), a.cropImage != nil)
	}
	defer os.Remove(svc.profilePhoto)
	uploaded, err := os.Open(svc.profilePhoto)
	if err != nil {
		t.Fatal(err)
	}
	defer uploaded.Close()
	img, _, err := image.Decode(uploaded)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 512 || img.Bounds().Dy() != 512 {
		t.Fatalf("cropped size = %v", img.Bounds())
	}
}

func TestScheduleMessageSendsFutureDate(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 700)
	a.draft.Set("later")
	a.openSchedule()
	tt.Advance(60 * time.Millisecond)
	if !a.scheduleOpen.Peek() || a.scheduleText.Peek() != "later" || !a.scheduleDate.Peek().After(time.Now()) {
		t.Fatalf("schedule dialog = open=%v text=%q date=%v", a.scheduleOpen.Peek(), a.scheduleText.Peek(), a.scheduleDate.Peek())
	}
	if err := tt.Click("Never"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Every day"); err != nil {
		t.Fatal(err)
	}
	if a.scheduleRepeat.Peek() != 86400 {
		t.Fatalf("repeat = %d", a.scheduleRepeat.Peek())
	}
	when := time.Now().Add(2 * time.Hour).Truncate(time.Minute)
	a.scheduleText.Set("scheduled text")
	a.scheduleDate.Set(when)
	a.saveSchedule()
	tt.Frame()
	if a.scheduleOpen.Peek() {
		t.Fatal("schedule dialog did not close")
	}
	if svc.scheduledText != "scheduled text" || !svc.scheduledWhen.Equal(when) || svc.scheduledRepeat != 86400 || a.draft.Peek() != "" {
		t.Fatalf("scheduled = %q %v repeat=%d draft=%q", svc.scheduledText, svc.scheduledWhen, svc.scheduledRepeat, a.draft.Peek())
	}
}

func TestScheduledMessagesListActions(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 700)
	a.openScheduledMessages()
	tt.Frame()
	if len(svc.scheduledLoads) != 1 || svc.scheduledLoads[0] != alice.Key {
		t.Fatalf("scheduled loads = %v", svc.scheduledLoads)
	}
	m := model.NewMessage()
	m.ID = 12
	m.Peer = alice.Key
	m.From = self.Key
	m.Out = true
	m.Date = time.Now().Add(2 * time.Hour)
	m.Text = "scheduled later"
	a.OnScheduledMessages(alice.Key, []*model.Message{m})
	tt.Frame()
	if !tt.HasText("scheduled later") {
		t.Fatalf("scheduled message missing: %v", tt.Texts())
	}
	a.sendScheduledNow(m)
	if len(svc.sentScheduled) != 1 || svc.sentScheduled[0] != 12 {
		t.Fatalf("sent scheduled = %v", svc.sentScheduled)
	}
	a.OnScheduledRemoved(alice.Key, []int{12})
	tt.Frame()
	if len(a.scheduledMsgs.Peek()) != 0 {
		t.Fatalf("scheduled after remove = %v", a.scheduledMsgs.Peek())
	}
}

func TestEditGroupInfo(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	group := &model.Peer{Key: model.ChatKey(9), Kind: model.PeerChat, ID: 9, Title: "Old Group", Bio: "old about", IsGroup: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(group)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 700)
	a.openGroupEditor(group)
	tt.Advance(60 * time.Millisecond)
	if !a.groupEditOpen.Peek() || a.groupTitle.Peek() != "Old Group" || a.groupAbout.Peek() != "old about" {
		t.Fatalf("group form = %v %q %q", a.groupEditOpen.Peek(), a.groupTitle.Peek(), a.groupAbout.Peek())
	}
	a.groupTitle.Set("New Group")
	a.groupAbout.Set("new about")
	a.saveGroupInfo()
	tt.Frame()
	if svc.editedPeer != group.Key || svc.editedTitle != "New Group" || svc.editedAbout != "new about" {
		t.Fatalf("edited = %q %q %q", svc.editedPeer, svc.editedTitle, svc.editedAbout)
	}
	a.OnPeerInfo(group.Key, "New Group", "new about")
	if group.Title != "New Group" || group.Bio != "new about" {
		t.Fatalf("peer info = %q %q", group.Title, group.Bio)
	}
}

func TestParseTelegramLink(t *testing.T) {
	cases := []struct {
		raw      string
		username string
		channel  int64
		message  int
		ok       bool
	}{
		{"https://t.me/alice", "alice", 0, 0, true},
		{"https://t.me/alice/42", "alice", 0, 42, true},
		{"t.me/alice/42", "alice", 0, 42, true},
		{"https://www.telegram.me/alice/42", "alice", 0, 42, true},
		{"https://t.me/c/123/7", "", 123, 7, true},
		{"https://t.me/s/channel/8", "channel", 0, 8, true},
		{"tg://resolve?domain=alice&post=9", "alice", 0, 9, true},
		{"https://example.com/alice/42", "", 0, 0, false},
		{"https://t.me/joinchat/abc", "", 0, 0, false},
	}
	for _, tc := range cases {
		username, channel, message, ok := parseTelegramLink(tc.raw)
		if username != tc.username || channel != tc.channel || message != tc.message || ok != tc.ok {
			t.Fatalf("%q = %q %d %d %v", tc.raw, username, channel, message, ok)
		}
	}
}

func TestOpenTelegramLinkResolvesAndJumps(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "Channel"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(channel)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.openTelegramLink("https://t.me/alice/5")
	if svc.resolvedUsername != "alice" || svc.resolvedMessage != 5 {
		t.Fatalf("resolve = %q %d", svc.resolvedUsername, svc.resolvedMessage)
	}
	a.OnLinkResolved(alice, 5)
	tt.Frame()
	if a.selected.Peek() != string(alice.Key) || len(svc.historyAt) == 0 ||
		svc.historyAt[len(svc.historyAt)-1] != (searchTarget{peer: alice.Key, id: 5}) {
		t.Fatalf("resolved jump = %q %+v", a.selected.Peek(), svc.historyAt)
	}
	a.selected.Set("")
	a.jumpID = 0
	a.openTelegramLink("https://t.me/c/42/7")
	if a.selected.Peek() != string(channel.Key) || len(svc.historyAt) == 0 ||
		svc.historyAt[len(svc.historyAt)-1] != (searchTarget{peer: channel.Key, id: 7}) {
		t.Fatalf("channel jump = %q %+v", a.selected.Peek(), svc.historyAt)
	}
}

func TestMemberListLoadsAndFilters(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "Channel", IsChannel: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", Username: "alice"}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob", Username: "bob"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(channel)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 700)
	a.openMembers(channel)
	tt.Frame()
	if len(svc.memberLoads) != 1 || svc.memberLoads[0] != channel.Key {
		t.Fatalf("member loads = %v", svc.memberLoads)
	}
	a.OnMembers(channel.Key, []*model.Peer{alice, bob}, 2, false)
	tt.Frame()
	if !tt.HasText("Alice") || !tt.HasText("Bob") || !tt.HasText("2 members") {
		t.Fatalf("members missing: %v", tt.Texts())
	}
	a.membersQuery.Set("bo")
	tt.Frame()
	if !tt.HasText("Bob") || tt.HasText("Alice") {
		t.Fatalf("member filter: %v", tt.Texts())
	}
	a.openMember(bob)
	tt.Frame()
	if a.selected.Peek() != string(bob.Key) {
		t.Fatalf("selected member = %q", a.selected.Peek())
	}
}

func TestChatBackgroundSetting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	ui.NewTester(a.View, 900, 640)
	a.setChatBackground("blue")
	if cfg.ChatBackground != "blue" || a.chatBackground.Peek() != "blue" || saved == 0 {
		t.Fatalf("background = %q signal=%q saved=%d", cfg.ChatBackground, a.chatBackground.Peek(), saved)
	}
	a.setChatBackground("unknown")
	if cfg.ChatBackground != "default" {
		t.Fatalf("normalized background = %q", cfg.ChatBackground)
	}
}

func TestProxyConnectionDiagnostics(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	a.openProxySettings()
	tt.Frame()
	if err := tt.Click("Test connection"); err != nil {
		t.Fatal(err)
	}
	if svc.connectionTests != 1 || !a.connectionChecking.Peek() {
		t.Fatalf("connection tests = %d checking=%v", svc.connectionTests, a.connectionChecking.Peek())
	}
	a.OnConnectionCheck(120*time.Millisecond, nil)
	tt.Frame()
	if a.connectionChecking.Peek() || !tt.HasText("Connected in 120 ms") {
		t.Fatalf("diagnostics = checking=%v texts=%v", a.connectionChecking.Peek(), tt.Texts())
	}
	a.OnConnectionCheck(0, errors.New("timeout"))
	tt.Frame()
	if !a.connectionFailed.Peek() || !tt.HasText("Connection failed: timeout") {
		t.Fatalf("failure diagnostics = failed=%v texts=%v", a.connectionFailed.Peek(), tt.Texts())
	}
}

func TestNotificationSoundSetting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	ui.NewTester(a.View, 900, 640)
	a.setNotificationSound(false)
	if cfg.NotificationSound || a.notificationSound.Peek() || saved == 0 {
		t.Fatalf("sound = %v signal=%v saved=%d", cfg.NotificationSound, a.notificationSound.Peek(), saved)
	}
}

func TestContactsCSVRoundTrip(t *testing.T) {
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", FirstName: "Alice", LastName: "Cooper", Phone: "+15550101234", Username: "alice", IsContact: true}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob", FirstName: "Bob", Phone: "+15550109999"}
	data := contactsToCSV([]*model.Peer{alice, bob})
	contacts, err := parseContactsCSV(bytes.NewReader(data))
	if err != nil || len(contacts) != 1 {
		t.Fatalf("contacts = %+v err=%v", contacts, err)
	}
	if contacts[0].First != "Alice" || contacts[0].Last != "Cooper" || contacts[0].Phone != "+15550101234" || contacts[0].Username != "alice" {
		t.Fatalf("contact = %+v", contacts[0])
	}
}

func TestRemoveMemberUpdatesList(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "Channel", IsChannel: true}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(channel)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.OnReady(self)
	a.membersPeer = channel.Key
	a.membersCount.Set(1)
	a.members.Set([]*model.Peer{bob})
	a.removeMemberNow(channel, bob)
	if svc.removedFrom != channel.Key || svc.removedMember != bob.Key {
		t.Fatalf("removed = %q %q", svc.removedFrom, svc.removedMember)
	}
	a.OnMemberRemoved(channel.Key, bob.Key)
	if len(a.members.Peek()) != 0 || a.membersCount.Peek() != 0 {
		t.Fatalf("members = %v count=%d", a.members.Peek(), a.membersCount.Peek())
	}
}

func TestInterfaceScaleSetting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	ui.NewTester(a.View, 900, 640)
	a.setUIScale(1.1)
	if cfg.UIScale != 1.1 || a.uiScale.Peek() != 1.1 || saved == 0 {
		t.Fatalf("scale = %v signal=%v saved=%d", cfg.UIScale, a.uiScale.Peek(), saved)
	}
	if a.ctx == nil || a.ctx.Zoom() < 1.09 || a.ctx.Zoom() > 1.11 {
		t.Fatalf("zoom = %v", a.ctx.Zoom())
	}
	a.setUIScale(4)
	if cfg.UIScale != 1 {
		t.Fatalf("normalized scale = %v", cfg.UIScale)
	}
}

func TestRescheduleScheduledMessage(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.scheduledPeer = alice.Key
	tt := ui.NewTester(a.View, 900, 700)
	m := model.NewMessage()
	m.ID = 14
	m.Peer = alice.Key
	m.From = self.Key
	m.Out = true
	m.Date = time.Now().Add(time.Hour)
	m.Text = "reschedule me"
	a.openReschedule(m)
	tt.Frame()
	if !a.scheduleOpen.Peek() || a.scheduleExistingID != 14 || a.scheduleText.Peek() != "reschedule me" {
		t.Fatalf("reschedule form = open=%v id=%d text=%q", a.scheduleOpen.Peek(), a.scheduleExistingID, a.scheduleText.Peek())
	}
	when := time.Now().Add(5 * time.Hour).Truncate(time.Minute)
	a.scheduleDate.Set(when)
	a.saveSchedule()
	tt.Frame()
	if svc.editedScheduledID != 14 || svc.editedScheduledText != "reschedule me" || !svc.editedScheduledWhen.Equal(when) {
		t.Fatalf("rescheduled = %d %q %v", svc.editedScheduledID, svc.editedScheduledText, svc.editedScheduledWhen)
	}
	if a.scheduleExistingID != 0 {
		t.Fatalf("existing id = %d", a.scheduleExistingID)
	}
}

func TestEditScheduledMediaCaption(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	a.scheduledPeer = alice.Key
	tt := ui.NewTester(a.View, 900, 700)
	m := model.NewMessage()
	m.ID = 15
	m.Peer = alice.Key
	m.From = self.Key
	m.Out = true
	m.Date = time.Now().Add(time.Hour)
	m.Text = "old caption"
	m.RepeatPeriod = 86400
	m.Media = model.Media{Kind: model.MediaPhoto, Width: 640, Height: 480}
	a.openReschedule(m)
	tt.Frame()
	if !a.scheduleOpen.Peek() || a.scheduleExistingID != 15 || a.scheduleExistingMedia != model.MediaPhoto {
		t.Fatalf("edit form = open=%v id=%d media=%v", a.scheduleOpen.Peek(), a.scheduleExistingID, a.scheduleExistingMedia)
	}
	if a.scheduleText.Peek() != "old caption" || a.scheduleRepeat.Peek() != 86400 {
		t.Fatalf("edit fields = %q repeat=%d", a.scheduleText.Peek(), a.scheduleRepeat.Peek())
	}
	when := time.Now().Add(5 * time.Hour).Truncate(time.Minute)
	a.scheduleText.Set("new caption")
	a.scheduleDate.Set(when)
	a.saveSchedule()
	tt.Frame()
	if svc.editedScheduledID != 15 || svc.editedScheduledText != "new caption" || !svc.editedScheduledWhen.Equal(when) || svc.editedScheduledRepeat != 86400 {
		t.Fatalf("edited media = %d %q %v repeat=%d", svc.editedScheduledID, svc.editedScheduledText, svc.editedScheduledWhen, svc.editedScheduledRepeat)
	}
}

func TestJoinRequestListActions(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "Channel", IsChannel: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(channel)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 700)
	a.openJoinRequests(channel)
	tt.Frame()
	if len(svc.joinLoads) != 1 || svc.joinLoads[0] != channel.Key {
		t.Fatalf("join loads = %v", svc.joinLoads)
	}
	request := model.JoinRequest{User: alice, About: "let me in", Date: time.Now()}
	a.OnJoinRequests(channel.Key, []model.JoinRequest{request}, 1)
	tt.Frame()
	if !tt.HasText("Alice") || !tt.HasText("let me in") || !tt.HasText("1 pending") {
		t.Fatalf("join request missing: %v", tt.Texts())
	}
	a.resolveJoinRequest(request, true)
	if svc.resolvedJoinUser != alice.Key || !svc.resolvedJoinOK {
		t.Fatalf("resolved = %q %v", svc.resolvedJoinUser, svc.resolvedJoinOK)
	}
	a.OnJoinRequestResolved(channel.Key, alice.Key, true)
	tt.Frame()
	if len(a.joinRequests.Peek()) != 0 {
		t.Fatalf("join requests = %v", a.joinRequests.Peek())
	}
}

func TestDeleteCustomFolder(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	ui.NewTester(a.View, 900, 640)
	a.OnFolders([]model.Folder{{ID: 2, Title: "Work"}})
	a.setFolderID(2)
	a.deleteFolderNow(2)
	if svc.deletedFolder != 2 {
		t.Fatalf("deleted folder = %d", svc.deletedFolder)
	}
	a.OnFolderDeleted(2)
	if len(a.folders.Peek()) != 0 || a.customFolder.Peek() != 0 {
		t.Fatalf("folders = %v current=%d", a.folders.Peek(), a.customFolder.Peek())
	}
}

func TestUploadGroupPhotoCallsService(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	group := &model.Peer{Key: model.ChatKey(9), Kind: model.PeerChat, ID: 9, Title: "Group", IsGroup: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(group)
	a.reg.Self = self
	a.OnReady(self)
	ui.NewTester(a.View, 900, 700)
	a.groupPeer = group.Key
	a.uploadGroupPhoto("/tmp/group.png")
	if svc.peerPhotoPath != "/tmp/group.png" {
		t.Fatalf("peer photo = %q", svc.peerPhotoPath)
	}
}

func TestRenameCustomFolder(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	a.OnFolders([]model.Folder{{ID: 2, Title: "Work", Emoticon: "💼"}})
	a.openFolderEditor(2, "Work", "💼")
	tt.Advance(60 * time.Millisecond)
	a.folderEditTitle.Set("Projects")
	a.folderEditEmoji.Set("🚀")
	a.saveFolderEdit()
	tt.Frame()
	if svc.renamedFolderID != 2 || svc.renamedTitle != "Projects" || svc.renamedEmoji != "🚀" {
		t.Fatalf("renamed = %d %q %q", svc.renamedFolderID, svc.renamedTitle, svc.renamedEmoji)
	}
	a.OnFolderRenamed(2, "Projects", "🚀")
	folders := a.folders.Peek()
	if len(folders) != 1 || folders[0].Title != "Projects" || folders[0].Emoticon != "🚀" {
		t.Fatalf("folders = %+v", folders)
	}
}

func TestCreateCustomFolder(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice), model.NewDialog(bob)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 700)
	a.openFolderCreate()
	tt.Advance(60 * time.Millisecond)
	a.folderCreateTitle.Set("Work")
	a.folderCreateEmoji.Set("💼")
	a.toggleFolderCreate(alice.Key)
	a.toggleFolderCreate(bob.Key)
	a.saveFolderCreate()
	tt.Frame()
	if a.folderCreateOpen.Peek() {
		t.Fatal("folder dialog did not close")
	}
	if svc.createdFolderTitle != "Work" || svc.createdFolderEmoji != "💼" || len(svc.createdFolderPeers) != 2 {
		t.Fatalf("created folder = %q %q %v", svc.createdFolderTitle, svc.createdFolderEmoji, svc.createdFolderPeers)
	}
}

func TestReorderCustomFolders(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	ui.NewTester(a.View, 900, 640)
	a.OnFolders([]model.Folder{{ID: 2, Title: "Work"}, {ID: 3, Title: "Friends"}})
	a.moveFolder(3, -1)
	folders := a.folders.Peek()
	if len(folders) != 2 || folders[0].ID != 3 || folders[1].ID != 2 {
		t.Fatalf("folders = %+v", folders)
	}
	if len(svc.folderOrder) != 2 || svc.folderOrder[0] != 3 || svc.folderOrder[1] != 2 {
		t.Fatalf("order = %v", svc.folderOrder)
	}
	a.OnFoldersOrder([]int{2, 3})
	folders = a.folders.Peek()
	if folders[0].ID != 2 || folders[1].ID != 3 {
		t.Fatalf("canonical folders = %+v", folders)
	}
}

func TestFolderColorTag(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	ui.NewTester(a.View, 900, 640)
	a.OnFolders([]model.Folder{{ID: 2, Title: "Work"}})
	a.setFolderColor(2, 3)
	if svc.folderColorID != 2 || svc.folderColor != 3 {
		t.Fatalf("folder color = %d %d", svc.folderColorID, svc.folderColor)
	}
	a.OnFolderColor(2, 3)
	folders := a.folders.Peek()
	if len(folders) != 1 || !folders[0].HasColor || folders[0].Color != 3 {
		t.Fatalf("folders = %+v", folders)
	}
}

func TestContactNoteEditing(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{
		Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice",
		FirstName: "Alice", IsContact: true, Note: "met at the conference",
	}
	svc := &fakeService{ready: true, self: self}
	store := &fakeStore{}
	a := newTestApp(&cfg, svc, Hooks{Store: store})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	ui.NewTester(a.View, 900, 640)
	a.openContactEditor(alice)
	if a.contactNote.Peek() != "met at the conference" {
		t.Fatalf("note = %q", a.contactNote.Peek())
	}
	a.contactNote.Set("prefers email")
	a.saveContact()
	if !svc.contactSaved || svc.contactNote != "prefers email" {
		t.Fatalf("saved note = %v %q", svc.contactSaved, svc.contactNote)
	}
	a.OnContactNote(alice.Key, "prefers email")
	if alice.Note != "prefers email" || store.notes[alice.Key] != "prefers email" {
		t.Fatalf("peer note = %q stored=%q", alice.Note, store.notes[alice.Key])
	}
	a.OnContactNote(alice.Key, "")
	if alice.Note != "" || store.notes[alice.Key] != "" {
		t.Fatalf("cleared note = %q stored=%q", alice.Note, store.notes[alice.Key])
	}
}

func TestPromoteAndDemoteMember(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "Channel", IsChannel: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", Username: "alice"}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob", Username: "bob"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(channel)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 700)
	a.membersPeer = channel.Key
	a.membersOpen.Set(true)
	a.OnMembers(channel.Key, []*model.Peer{alice, bob}, 2, true)
	tt.Frame()
	if !a.membersCanManage.Peek() {
		t.Fatal("admin management is hidden")
	}
	a.openAdminEditor(bob)
	if !a.promoteOpen.Peek() || a.promoteEditing {
		t.Fatalf("promote dialog = %v editing=%v", a.promoteOpen.Peek(), a.promoteEditing)
	}
	if !a.promoteChange.Peek() || !a.promoteDelete.Peek() || !a.promoteBan.Peek() {
		t.Fatal("default rights are not set")
	}
	a.promoteRank.Set("Moderator")
	a.promoteChange.Set(false)
	a.saveAdminEditor()
	if a.promoteOpen.Peek() {
		t.Fatal("promote dialog did not close")
	}
	if svc.promotedPeer != channel.Key || svc.promotedMember != bob.Key || svc.promotedRank != "Moderator" {
		t.Fatalf("promoted = %q %q %q", svc.promotedPeer, svc.promotedMember, svc.promotedRank)
	}
	if svc.promotedRights.ChangeInfo || !svc.promotedRights.BanUsers || !svc.promotedRights.Other {
		t.Fatalf("rights = %+v", svc.promotedRights)
	}
	a.OnMemberPromoted(channel.Key, bob.Key, svc.promotedRights, "Moderator")
	tt.Frame()
	if !bob.IsAdmin || bob.AdminRank != "Moderator" {
		t.Fatalf("bob role = admin=%v rank=%q", bob.IsAdmin, bob.AdminRank)
	}
	if !tt.HasText("Moderator") {
		t.Fatalf("role is missing: %v", tt.Texts())
	}
	a.demoteAdminNow(channel, bob)
	if svc.demotedPeer != channel.Key || svc.demotedMember != bob.Key {
		t.Fatalf("demoted = %q %q", svc.demotedPeer, svc.demotedMember)
	}
	a.OnMemberDemoted(channel.Key, bob.Key)
	tt.Frame()
	if bob.IsAdmin || bob.AdminRank != "" {
		t.Fatalf("bob role after demotion = admin=%v rank=%q", bob.IsAdmin, bob.AdminRank)
	}
}

func TestReorderCustomFoldersByDrag(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.OnFolders([]model.Folder{{ID: 2, Title: "W"}, {ID: 3, Title: "F"}})
	tt.Frame()
	from, ok := tt.Find("W")
	if !ok {
		t.Fatalf("W tab missing: %v", tt.Texts())
	}
	to, ok := tt.Find("F")
	if !ok {
		t.Fatalf("F tab missing: %v", tt.Texts())
	}
	tt.Press(from.Center(), 0)
	tt.MoveTo(ui.Point{X: from.Center().X + 8, Y: from.Center().Y + 8})
	tt.MoveTo(to.Center())
	if a.folderDragging.Peek() != 2 || a.folderDropTarget.Peek() != 3 {
		t.Fatalf("drag state = %d %d", a.folderDragging.Peek(), a.folderDropTarget.Peek())
	}
	tt.Release(to.Center())
	tt.Frame()
	folders := a.folders.Peek()
	if len(folders) != 2 || folders[0].ID != 3 || folders[1].ID != 2 {
		t.Fatalf("folders after drag = %+v", folders)
	}
	if len(svc.folderOrder) != 2 || svc.folderOrder[0] != 3 || svc.folderOrder[1] != 2 {
		t.Fatalf("order = %v", svc.folderOrder)
	}
	if a.folderDragging.Peek() != 0 || a.folderDropTarget.Peek() != 0 {
		t.Fatalf("drag state after drop = %d %d", a.folderDragging.Peek(), a.folderDropTarget.Peek())
	}
	from, ok = tt.Find("F")
	if !ok {
		t.Fatalf("F tab missing after drag: %v", tt.Texts())
	}
	to, ok = tt.Find("W")
	if !ok {
		t.Fatalf("W tab missing after drag: %v", tt.Texts())
	}
	tt.Drag(from.Center(), to.Center())
	tt.Frame()
	folders = a.folders.Peek()
	if len(folders) != 2 || folders[0].ID != 2 || folders[1].ID != 3 {
		t.Fatalf("folders after drag back = %+v", folders)
	}
}

func TestMoveCustomFolderToIndex(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	ui.NewTester(a.View, 900, 640)
	a.OnFolders([]model.Folder{{ID: 2, Title: "A"}, {ID: 3, Title: "B"}, {ID: 4, Title: "C"}})
	a.moveFolderTo(4, 2)
	assertFolderOrder(t, a, []int{4, 2, 3})
	a.moveFolderTo(2, 3)
	assertFolderOrder(t, a, []int{4, 3, 2})
	a.moveFolderTo(3, 4)
	assertFolderOrder(t, a, []int{3, 4, 2})
	if len(svc.folderOrder) != 3 || svc.folderOrder[0] != 3 || svc.folderOrder[1] != 4 || svc.folderOrder[2] != 2 {
		t.Fatalf("saved order = %v", svc.folderOrder)
	}
}

func assertFolderOrder(t *testing.T, a *App, want []int) {
	t.Helper()
	folders := a.folders.Peek()
	if len(folders) != len(want) {
		t.Fatalf("folders = %+v", folders)
	}
	for i, id := range want {
		if folders[i].ID != id {
			t.Fatalf("folders = %+v, want %v", folders, want)
		}
	}
}

func TestSearchDateAndFolderFilters(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.openGlobalSearch()
	a.OnFolders([]model.Folder{{ID: 3, Title: "Work"}})
	a.searchQuery.Set("hello")
	tt.Frame()
	if !tt.HasText("Date: Any time") || !tt.HasText("Folder: All chats") {
		t.Fatalf("search filters missing: %v", tt.Texts())
	}
	if err := tt.Click("Date: Any time"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Last week"); err != nil {
		t.Fatal(err)
	}
	if a.searchDate.Peek() != "week" {
		t.Fatalf("date filter = %q", a.searchDate.Peek())
	}
	if len(svc.searchOptions) != 1 {
		t.Fatalf("date search calls = %d", len(svc.searchOptions))
	}
	first := svc.searchOptions[0]
	if first.Filter != model.SearchFilterAll || first.FolderID != -1 || first.MinDate.IsZero() {
		t.Fatalf("date options = %+v", first)
	}
	if first.MinDate.After(time.Now().Add(-6 * 24 * time.Hour)) {
		t.Fatalf("week filter starts too late: %v", first.MinDate)
	}
	stale := model.NewMessage()
	stale.ID = 1
	stale.Peer = model.UserKey(8)
	stale.Date = time.Now()
	a.OnSearchResults("hello", searchOptionsAll(), []*model.Message{stale}, true, false)
	if len(a.searchResults.Peek()) != 0 {
		t.Fatal("stale date response was applied")
	}
	a.OnSearchResults("hello", a.searchOptions(), []*model.Message{stale}, true, false)
	if len(a.searchResults.Peek()) != 1 {
		t.Fatal("current date response was dropped")
	}
	if err := tt.Click("Folder: All chats"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Work"); err != nil {
		t.Fatal(err)
	}
	if a.searchFolder.Peek() != 3 {
		t.Fatalf("folder filter = %d", a.searchFolder.Peek())
	}
	if len(svc.searchOptions) != 2 {
		t.Fatalf("folder search calls = %d", len(svc.searchOptions))
	}
	second := svc.searchOptions[1]
	if second.FolderID != 3 || second.MinDate.IsZero() {
		t.Fatalf("folder options = %+v", second)
	}
	a.setSearchDate("any")
	last := svc.searchOptions[len(svc.searchOptions)-1]
	if !last.MinDate.IsZero() {
		t.Fatalf("any-time filter = %v", last.MinDate)
	}
}

func TestChatSearchSenderFilter(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	channel := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "Channel", IsChannel: true}
	bob := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Bob", Username: "bob"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(channel)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.searchPeer = channel.Key
	a.searchScope.Set("chat")
	a.searchQuery.Set("hello")
	a.resetSearchFilters()
	a.openSearchDialog()
	tt.Frame()
	if !tt.HasText("From: Anyone") {
		t.Fatalf("sender filter missing: %v", tt.Texts())
	}
	if err := tt.Click("From: Anyone"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.searchFromOpen.Peek() {
		t.Fatal("sender picker did not open")
	}
	if len(svc.memberLoads) != 1 || svc.memberLoads[0] != channel.Key {
		t.Fatalf("member loads = %v", svc.memberLoads)
	}
	a.OnMembers(channel.Key, []*model.Peer{bob}, 1, false)
	tt.Frame()
	if len(a.searchFromList.Peek()) != 1 || a.searchFromLoading.Peek() {
		t.Fatalf("picker members = %v loading=%v", a.searchFromList.Peek(), a.searchFromLoading.Peek())
	}
	if !tt.HasText("Search from") || !tt.HasText("Anyone") || !tt.HasText("Bob") {
		t.Fatalf("picker texts = %v", tt.Texts())
	}
	a.selectSearchFrom(bob)
	if a.searchFrom.Peek() != string(bob.Key) || a.searchFromOpen.Peek() {
		t.Fatalf("sender = %q open=%v", a.searchFrom.Peek(), a.searchFromOpen.Peek())
	}
	if len(svc.chatSearchOptions) == 0 {
		t.Fatal("chat search was not sent")
	}
	opts := svc.chatSearchOptions[len(svc.chatSearchOptions)-1]
	if opts.From != bob.Key || opts.Filter != model.SearchFilterAll {
		t.Fatalf("chat search options = %+v", opts)
	}
	a.clearSearchFrom()
	opts = svc.chatSearchOptions[len(svc.chatSearchOptions)-1]
	if a.searchFrom.Peek() != "" || opts.From != "" {
		t.Fatalf("cleared sender = %q %q", a.searchFrom.Peek(), opts.From)
	}
}

func TestChatSearchSenderPickerForUser(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	ui.NewTester(a.View, 900, 640)
	a.searchPeer = alice.Key
	a.searchScope.Set("chat")
	a.openSearchFromPicker()
	if len(svc.memberLoads) != 0 {
		t.Fatalf("private chat loaded channel members: %v", svc.memberLoads)
	}
	members := a.searchFromList.Peek()
	if len(members) != 2 || members[0] != self || members[1] != alice || a.searchFromLoading.Peek() {
		t.Fatalf("private chat senders = %v loading=%v", members, a.searchFromLoading.Peek())
	}
}

func TestForumTopicsAndMessageScoping(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	forum := &model.Peer{
		Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42,
		Title: "Forum", IsChannel: true, IsForum: true,
	}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(forum)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 700)
	a.openChat(forum.Key)
	tt.Frame()
	if a.activeTopic.Peek() != 1 || len(svc.topicLoads) == 0 || svc.topicLoads[len(svc.topicLoads)-1] != forum.Key {
		t.Fatalf("forum open = topic %d loads %v", a.activeTopic.Peek(), svc.topicLoads)
	}
	if len(svc.historyTopics) == 0 || svc.historyTopics[len(svc.historyTopics)-1] != 1 {
		t.Fatalf("history topics = %v", svc.historyTopics)
	}
	a.OnTopics(forum.Key, []*model.Topic{{ID: 5, Title: "News", IconColor: 0x6fb9f0, Unread: 2}})
	tt.Frame()
	if !tt.HasText("General") || !tt.HasText("News") {
		t.Fatalf("topic tabs missing: %v", tt.Texts())
	}
	if err := tt.Click("News"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.activeTopic.Peek() != 5 {
		t.Fatalf("active topic = %d", a.activeTopic.Peek())
	}
	if svc.historyTopics[len(svc.historyTopics)-1] != 5 {
		t.Fatalf("topic history loads = %v", svc.historyTopics)
	}
	h := a.currentHistory()
	if h == nil || h.TopicID != 5 || len(h.Messages) != 0 {
		t.Fatalf("topic history = %+v", h)
	}
	message := model.NewMessage()
	message.ID = 10
	message.Peer = forum.Key
	message.From = self.Key
	message.TopicID = 5
	message.Date = time.Now()
	message.Text = "topic five"
	a.OnHistory(forum.Key, 5, []*model.Message{message}, true, false)
	tt.Frame()
	if !tt.HasText("topic five") {
		t.Fatalf("topic message missing: %v", tt.Texts())
	}
	a.openTopicCreate()
	a.topicCreateTitle.Set("Support")
	a.saveTopicCreate()
	if svc.createdTopicPeer != forum.Key || svc.createdTopicTitle != "Support" {
		t.Fatalf("created topic = %q %q", svc.createdTopicPeer, svc.createdTopicTitle)
	}
	a.OnTopicCreated(forum.Key, &model.Topic{ID: 7, Title: "Support"})
	tt.Frame()
	if a.activeTopic.Peek() != 7 || !tt.HasText("Support") {
		t.Fatalf("new topic = %d texts=%v", a.activeTopic.Peek(), tt.Texts())
	}
	other := model.NewMessage()
	other.ID = 11
	other.Peer = forum.Key
	other.From = self.Key
	other.TopicID = 5
	other.Date = time.Now()
	other.Text = "other topic"
	a.OnNewMessage(other)
	h = a.currentHistory()
	if h == nil || h.MessageByID(11) != nil {
		t.Fatal("message from another topic entered the active history")
	}
	a.setActiveTopic(5)
	a.OnNewMessage(other)
	h = a.currentHistory()
	if h == nil || h.MessageByID(11) == nil {
		t.Fatal("message did not enter its active topic")
	}
}

func TestEmojiCategories(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 700)
	if err := tt.Click("Alice"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	a.emojiOpen.Set(true)
	tt.Frame()
	if !tt.HasText("😀") {
		t.Fatalf("emoji panel missing: %v", tt.Texts())
	}
	if err := tt.Click("Animals & nature"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.emojiCategory.Peek() != 2 || !tt.HasText("🐶") {
		t.Fatalf("nature category = %d texts=%v", a.emojiCategory.Peek(), tt.Texts())
	}
	for i, category := range emojiCategories {
		if len(category.emojis) == 0 {
			t.Fatalf("category %d has no emoji", i)
		}
	}
}

func TestLockedSessionUnlock(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, locked: true}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("Græm is locked") {
		t.Fatalf("lock screen missing: %v", tt.Texts())
	}
	svc.unlockErr = errors.New("wrong")
	a.lockPass.Set("bad")
	a.unlockSession()
	tt.Frame()
	if !tt.HasText("Wrong passcode.") || !a.locked.Peek() {
		t.Fatalf("wrong passcode = locked=%v texts=%v", a.locked.Peek(), tt.Texts())
	}
	svc.unlockErr = nil
	a.lockPass.Set("secret")
	a.unlockSession()
	tt.Frame()
	if a.locked.Peek() || svc.unlockedPass != "secret" || tt.HasText("Græm is locked") {
		t.Fatalf("unlock = locked=%v pass=%q texts=%v", a.locked.Peek(), svc.unlockedPass, tt.Texts())
	}
}

func TestSessionPasscodeDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	a.openPasscodeDialog()
	tt.Frame()
	a.passcodeNew.Set("1234")
	a.passcodeConfirm.Set("1234")
	a.savePasscode()
	if svc.passcodeNext != "1234" || !svc.passcodeEnabled || !a.passcodeEnabled.Peek() || a.passcodeOpen.Peek() {
		t.Fatalf("set passcode = next=%q enabled=%v signal=%v open=%v", svc.passcodeNext, svc.passcodeEnabled, a.passcodeEnabled.Peek(), a.passcodeOpen.Peek())
	}
	a.openPasscodeDialog()
	a.passcodeCurrent.Set("1234")
	a.passcodeNew.Set("5678")
	a.passcodeConfirm.Set("5678")
	a.savePasscode()
	if svc.passcodeCurrent != "1234" || svc.passcodeNext != "5678" {
		t.Fatalf("change passcode = %q %q", svc.passcodeCurrent, svc.passcodeNext)
	}
	a.openPasscodeDialog()
	a.passcodeCurrent.Set("5678")
	a.removePasscode()
	if svc.passcodeEnabled || a.passcodeEnabled.Peek() || a.passcodeOpen.Peek() {
		t.Fatalf("remove passcode = enabled=%v signal=%v open=%v", svc.passcodeEnabled, a.passcodeEnabled.Peek(), a.passcodeOpen.Peek())
	}
	a.openPasscodeDialog()
	a.passcodeNew.Set("1234")
	a.passcodeConfirm.Set("9999")
	a.savePasscode()
	if a.passcodeErr.Peek() == "" || !a.passcodeOpen.Peek() {
		t.Fatalf("mismatch = err=%q open=%v", a.passcodeErr.Peek(), a.passcodeOpen.Peek())
	}
}

func TestAccountSwitcher(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{
		ready: true,
		accounts: []model.Account{
			{ID: 1, Title: "Alice", Active: true},
			{ID: 2, Title: "Bob"},
		},
	}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if !tt.HasText("Saved accounts") || !tt.HasText("Alice") || !tt.HasText("Bob") {
		t.Fatalf("saved accounts missing: %v", tt.Texts())
	}
	if err := tt.Click("Bob"); err != nil {
		t.Fatal(err)
	}
	if svc.switchedAccount != 2 {
		t.Fatalf("switched = %d", svc.switchedAccount)
	}
	a.passcodeEnabled.Set(true)
	svc.switchedAccount = 0
	a.switchAccount(1)
	if svc.switchedAccount != 0 {
		t.Fatal("switched accounts with a passcode set")
	}
	a.passcodeEnabled.Set(false)
	a.addAccount()
	if svc.addAccountCalls != 1 {
		t.Fatalf("add account calls = %d", svc.addAccountCalls)
	}
	accounts := []model.Account{{ID: 2, Title: "Bob", Active: true}}
	a.OnAccountSwitched(accounts)
	if len(a.accounts.Peek()) != 1 || !a.accounts.Peek()[0].Active {
		t.Fatalf("accounts after switch = %+v", a.accounts.Peek())
	}
}

func TestQRCodeExpiryAndRefresh(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: false}
	a := newTestApp(&cfg, svc, Hooks{})
	a.OnAuth(graemtg.AuthState{Step: graemtg.StepQR})
	a.OnQRToken(graemtg.QRToken{
		Image:   image.NewRGBA(image.Rect(0, 0, 1, 1)),
		Expires: time.Now().Add(time.Hour),
	})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	contains := func(want string) bool {
		for _, text := range tt.Texts() {
			if strings.Contains(text, want) {
				return true
			}
		}
		return false
	}
	if !contains("QR code expires in") {
		t.Fatalf("expiry missing: %v", tt.Texts())
	}
	a.qrExpires.Set(time.Now().Add(-time.Second))
	a.tick.Update(func(v int) int { return v + 1 })
	tt.Frame()
	if !tt.HasText("QR code expired. Refresh to try again.") {
		t.Fatalf("expired text missing: %v", tt.Texts())
	}
	if err := tt.Click("Refresh"); err != nil {
		t.Fatal(err)
	}
	if !svc.qrStarted {
		t.Fatal("refresh did not restart QR login")
	}
}

func TestForumCachedTopics(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	forum := &model.Peer{Key: model.ChannelKey(42), Kind: model.PeerChannel, ID: 42, Title: "Forum", IsChannel: true, IsForum: true}
	svc := &fakeService{ready: true, self: self}
	store := &fakeStore{topics: map[model.PeerKey][]model.Topic{
		forum.Key: {{ID: 9, Title: "Cached topic"}},
	}}
	a := newTestApp(&cfg, svc, Hooks{Store: store})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(forum)
	a.reg.Self = self
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	a.openChat(forum.Key)
	for i := 0; i < 200 && !tt.HasText("Cached topic"); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !tt.HasText("Cached topic") {
		t.Fatalf("cached topics missing: %v", tt.Texts())
	}
	a.OnTopics(forum.Key, []*model.Topic{{ID: 10, Title: "Fresh topic"}})
	tt.Frame()
	if len(store.topics[forum.Key]) != 1 || store.topics[forum.Key][0].ID != 10 {
		t.Fatalf("persisted topics = %+v", store.topics[forum.Key])
	}
}

func TestCloudWallpaperSave(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { return nil }})
	ui.NewTester(a.View, 900, 640)
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	a.saveCloudWallpaper(buf.Bytes())
	if cfg.CloudWallpaperFile == "" || a.chatWallpaper.Peek() == nil {
		t.Fatalf("wallpaper = %q bitmap=%v", cfg.CloudWallpaperFile, a.chatWallpaper.Peek())
	}
	if _, err := os.Stat(cfg.CloudWallpaperFile); err != nil {
		t.Fatalf("wallpaper file: %v", err)
	}
	a.clearCloudWallpaper()
	if cfg.CloudWallpaperFile != "" || a.chatWallpaper.Peek() != nil {
		t.Fatalf("cleared wallpaper = %q %v", cfg.CloudWallpaperFile, a.chatWallpaper.Peek())
	}
}

func TestTwoStepPasswordFlow(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, twoStepState: model.TwoStepState{Enabled: true, Hint: "pet name"}}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openTwoStepDialog()
	for i := 0; i < 200 && (a.twoStepLoading.Peek() || !a.twoStepStateReady); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.twoStepStateReady || !a.twoStepEnabled.Peek() || a.twoStepHintInput.Peek() != "pet name" {
		t.Fatalf("two-step state ready=%v enabled=%v hint=%q", a.twoStepStateReady, a.twoStepEnabled.Peek(), a.twoStepHintInput.Peek())
	}
	a.twoStepCurrent.Set("old-password")
	a.twoStepNew.Set("new-password")
	a.twoStepHintInput.Set("new hint")
	a.saveTwoStepPassword()
	for i := 0; i < 200 && svc.twoStepNew == ""; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.twoStepCurrent != "old-password" || svc.twoStepNew != "new-password" || svc.twoStepHint != "new hint" {
		t.Fatalf("two-step save = %q %q %q", svc.twoStepCurrent, svc.twoStepNew, svc.twoStepHint)
	}
	if a.twoStepOpen.Peek() || a.twoStepEnabled.Peek() != true || a.twoStepHint.Peek() != "new hint" {
		t.Fatalf("two-step after save open=%v enabled=%v hint=%q", a.twoStepOpen.Peek(), a.twoStepEnabled.Peek(), a.twoStepHint.Peek())
	}
}

func TestSharedMediaDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	peer := &model.Peer{
		Key: model.UserKey(42), Kind: model.PeerUser, ID: 42, AccessHash: 43,
		Title: "Alice", Sig: ui.NewSignal(0),
	}
	photo := model.NewMessage()
	photo.ID = 1
	photo.Peer = peer.Key
	photo.Media.Kind = model.MediaPhoto
	photo.Media.Location = model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 11, AccessHash: 12}
	file := model.NewMessage()
	file.ID = 2
	file.Peer = peer.Key
	file.Media.Kind = model.MediaFile
	file.Media.FileName = "brief.pdf"
	file.Media.Size = 2048
	link := model.NewMessage()
	link.ID = 3
	link.Peer = peer.Key
	link.Media.URL = "https://example.com/post"
	link.Media.Title = "Example post"
	svc := &fakeService{ready: true, sharedMedia: []*model.Message{photo, file, link}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(peer)
	tt := ui.NewTester(a.View, 1000, 720)
	tt.Frame()
	a.openSharedMedia(peer)
	for i := 0; i < 200 && (a.sharedLoading.Peek() || len(a.sharedItems.Peek()) != 3); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.sharedOpen.Peek() || svc.sharedMediaFilter != model.SearchFilterMedia || len(a.sharedItems.Peek()) != 3 {
		t.Fatalf("shared media = %+v filter=%q open=%v", a.sharedItems.Peek(), svc.sharedMediaFilter, a.sharedOpen.Peek())
	}
	a.setSharedFilter(model.SearchFilterLinks)
	for i := 0; i < 200 && svc.sharedMediaFilter != model.SearchFilterLinks; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.sharedFilter.Peek() != model.SearchFilterLinks || a.sharedOffset != 3 {
		t.Fatalf("shared links filter=%q offset=%d", a.sharedFilter.Peek(), a.sharedOffset)
	}
	a.loadMoreSharedMedia()
	for i := 0; i < 200 && svc.sharedMediaOffset != 3; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.sharedMediaOffset != 3 {
		t.Fatalf("shared load more offset = %d", svc.sharedMediaOffset)
	}
	if sharedMessageLink(link) != "https://example.com/post" {
		t.Fatalf("shared link = %q", sharedMessageLink(link))
	}
	a.closeSharedMedia()
	if a.sharedOpen.Peek() {
		t.Fatal("shared media dialog did not close")
	}
}

func TestInviteLinkDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	channel := &model.Peer{
		Key: model.ChannelKey(320), Kind: model.PeerChannel, ID: 320, AccessHash: 321,
		Title: "Design", IsChannel: true, Sig: ui.NewSignal(0),
	}
	svc := &fakeService{ready: true, inviteLinks: []model.ExportedInvite{
		{Link: "https://t.me/+design", Permanent: true, Usage: 4},
		{Link: "https://t.me/+limited", Title: "Launch", Usage: 2, UsageLimit: 10},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(channel)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openInviteLinkDialog(channel)
	for i := 0; i < 200 && (a.inviteLinkLoading.Peek() || len(a.inviteLinks.Peek()) == 0); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if len(a.inviteLinks.Peek()) != 2 || !a.inviteLinkOpen.Peek() {
		t.Fatalf("invite links = %+v open=%v", a.inviteLinks.Peek(), a.inviteLinkOpen.Peek())
	}
	a.setInviteAllAdmins(true)
	for i := 0; i < 200 && !svc.inviteAllAdmins; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !svc.inviteAllAdmins {
		t.Fatal("all-admin invite filter not applied")
	}
	a.showInviteForm(nil)
	a.inviteTitle.Set("Partners")
	a.inviteLimit.Set("25")
	a.inviteDays.Set("7")
	a.inviteRequest.Set(true)
	svc.createdInvite = model.ExportedInvite{Link: "https://t.me/+partners", Title: "Partners", UsageLimit: 25}
	a.saveInviteForm()
	for i := 0; i < 200 && (svc.inviteCreateTitle != "Partners" || a.inviteBusy.Peek()); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.inviteCreateLimit != 25 || !svc.inviteCreateRequest || svc.inviteCreateExpire.IsZero() || a.inviteFormOpen.Peek() {
		t.Fatalf("create invite = %q/%d/%v open=%v", svc.inviteCreateTitle, svc.inviteCreateLimit, svc.inviteCreateExpire, a.inviteFormOpen.Peek())
	}
	invite := a.inviteLinks.Peek()[1]
	a.showInviteForm(&invite)
	a.inviteTitle.Set("Launch 2")
	a.inviteLimit.Set("")
	a.saveInviteForm()
	for i := 0; i < 200 && (svc.inviteEditTitle != "Launch 2" || a.inviteBusy.Peek()); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.inviteEditLink != invite.Link || svc.inviteEditLimit != 0 || svc.inviteEditRevoke {
		t.Fatalf("edit invite = %+v", svc)
	}
	a.revokeInviteLink(invite)
	for i := 0; i < 200 && (svc.inviteEditRevoke == false || a.inviteBusy.Peek()); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !svc.inviteEditRevoke {
		t.Fatal("invite link was not revoked")
	}
	a.closeInviteLinkDialog()
	if a.inviteLinkOpen.Peek() {
		t.Fatal("invite link dialog did not close")
	}
}

func TestInvitePreviewAndJoin(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	joined := &model.Peer{
		Key: model.ChannelKey(300), Kind: model.PeerChannel, ID: 300, AccessHash: 301,
		Title: "Private Club", IsChannel: true, Sig: ui.NewSignal(0),
	}
	svc := &fakeService{ready: true, invitePreview: &model.PeerPreview{
		Title: "Private Club", About: "Invite only.", Members: 42, InviteHash: "abc",
	}, invitedPeer: joined}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openInvitePreview("abc")
	for i := 0; i < 200 && (a.previewLoading.Peek() || a.preview.Peek() == nil); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.preview.Peek() == nil || a.preview.Peek().Title != "Private Club" || a.preview.Peek().InviteHash != "abc" {
		t.Fatalf("invite preview = %+v", a.preview.Peek())
	}
	a.joinPreviewPeer()
	for i := 0; i < 200 && a.selected.Peek() == ""; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.selected.Peek() != string(joined.Key) || a.previewOpen.Peek() {
		t.Fatalf("after invite join selected=%q open=%v", a.selected.Peek(), a.previewOpen.Peek())
	}
}

func TestParseInviteLink(t *testing.T) {
	for _, raw := range []string{
		"https://t.me/+abc123",
		"t.me/joinchat/abc123",
		"tg://join?invite=abc123",
	} {
		if hash, ok := parseInviteLink(raw); !ok || hash != "abc123" {
			t.Fatalf("invite link %q = %q %v", raw, hash, ok)
		}
	}
	if _, ok := parseInviteLink("https://t.me/designhub"); ok {
		t.Fatal("public link parsed as invite")
	}
}

func TestStoryMentionOpensViewer(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	story := model.NewMessage()
	story.ID = 7
	story.Peer = alice.Key
	story.From = alice.Key
	story.Date = time.Now().Add(-time.Hour)
	story.Text = "story caption"
	story.Media = model.Media{
		Kind: model.MediaPhoto, Width: 720, Height: 1280,
		Location: model.MediaLocation{Kind: model.LocationPhoto, PhotoID: 77, AccessHash: 9},
	}
	svc := &fakeService{ready: true, self: self, storyMsg: story}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	mention := model.NewMessage()
	mention.ID = 6
	mention.Peer = alice.Key
	mention.From = alice.Key
	mention.Date = time.Now()
	mention.Media = model.Media{
		Kind: model.MediaStory, StoryPeer: alice.Key, StoryID: 7, StoryMention: true,
	}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{mention}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Mentioned in a story"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200 && !a.viewerOpen.Peek(); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.storyPeer != alice.Key || svc.storyID != 7 {
		t.Fatalf("story request = %q %d", svc.storyPeer, svc.storyID)
	}
	if !a.viewerOpen.Peek() || a.viewerMsg.Peek() != story {
		t.Fatalf("story viewer open=%v msg=%+v", a.viewerOpen.Peek(), a.viewerMsg.Peek())
	}
}

func TestStoryUnavailableKeepsViewerClosed(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, storyErr: errors.New("gone")}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.OnReady(self)
	mention := model.NewMessage()
	mention.ID = 6
	mention.Peer = alice.Key
	mention.From = alice.Key
	mention.Date = time.Now()
	mention.Media = model.Media{Kind: model.MediaStory, StoryPeer: alice.Key, StoryID: 7}
	a.selected.Set(string(alice.Key))
	a.OnHistory(alice.Key, 0, []*model.Message{mention}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Story"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && svc.storyID == 0; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
	if a.viewerOpen.Peek() {
		t.Fatal("unavailable story opened viewer")
	}
}

func TestServicePeerMissingOpensUnavailablePreview(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, peerPreviewErr: errors.New("no access hash")}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	key := model.ChannelKey(321)
	a.openServicePeer(key)
	for i := 0; i < 200 && (a.previewLoading.Peek() || a.preview.Peek() == nil); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	data := a.preview.Peek()
	if !a.previewOpen.Peek() || data == nil || !data.Unavailable || data.Peer == nil || data.Peer.Key != key {
		t.Fatalf("unavailable preview = %+v open=%v", data, a.previewOpen.Peek())
	}
}

func TestChatPreviewOfflineFallback(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	channel := &model.Peer{
		Key: model.ChannelKey(210), Kind: model.PeerChannel, ID: 210,
		Title: "Cached Channel", IsChannel: true, Sig: ui.NewSignal(0),
	}
	svc := &fakeService{ready: true, peerPreviewErr: errors.New("offline")}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(channel)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openChatPreview(channel)
	for i := 0; i < 200 && (a.previewLoading.Peek() || a.preview.Peek() == nil); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	data := a.preview.Peek()
	if data == nil || !data.Unavailable || data.Peer == nil || data.Peer.Key != channel.Key {
		t.Fatalf("offline preview = %+v", data)
	}
}

func TestChatPreviewJoin(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	community := &model.Peer{
		Key: model.ChannelKey(200), Kind: model.PeerChannel, ID: 200, AccessHash: 201,
		Title: "Design Hub", Username: "designhub", IsChannel: true, Sig: ui.NewSignal(0),
	}
	preview := &model.PeerPreview{
		Peer:    community,
		About:   "A place for design notes.",
		Members: 1200,
	}
	svc := &fakeService{ready: true, peerPreview: preview}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(community)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.openServicePeer(community.Key)
	for i := 0; i < 200 && (a.previewLoading.Peek() || a.preview.Peek() == nil); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.previewOpen.Peek() || a.preview.Peek() == nil || a.preview.Peek().About != "A place for design notes." {
		t.Fatalf("preview = %+v open=%v", a.preview.Peek(), a.previewOpen.Peek())
	}
	a.joinPreviewPeer()
	for i := 0; i < 200 && (svc.joinedPeer == nil || a.previewOpen.Peek() || a.selected.Peek() != string(community.Key)); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.joinedPeer == nil || svc.joinedPeer.Key != community.Key {
		t.Fatalf("joined peer = %+v", svc.joinedPeer)
	}
	if a.previewOpen.Peek() || a.selected.Peek() != string(community.Key) || a.reg.Dialog(community.Key) == nil {
		t.Fatalf("after join open=%v selected=%q dialog=%v", a.previewOpen.Peek(), a.selected.Peek(), a.reg.Dialog(community.Key))
	}
}

func TestAuthorizationsLoadAndTerminate(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	current := model.Authorization{
		Hash: 1, Current: true, DeviceModel: "This laptop", Platform: "Linux",
		DateActive: time.Now(),
	}
	other := model.Authorization{
		Hash: 2, DeviceModel: "Phone", Platform: "Android", IP: "203.0.113.4",
		DateActive: time.Now().Add(-time.Hour),
	}
	svc := &fakeService{ready: true, authorizations: []model.Authorization{current, other}}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.loadAuthorizations()
	for i := 0; i < 200 && (a.authsLoading.Peek() || !a.authsLoaded); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.authsLoaded || len(a.authorizations.Peek()) != 2 {
		t.Fatalf("authorizations = %+v loaded=%v", a.authorizations.Peek(), a.authsLoaded)
	}
	a.terminateAuthorization(other)
	for i := 0; i < 200 && (svc.terminatedHash == 0 || len(a.authorizations.Peek()) != 1); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.terminatedHash != 2 || len(a.authorizations.Peek()) != 1 || a.authorizations.Peek()[0].Hash != 1 {
		t.Fatalf("terminated = %d authorizations=%+v", svc.terminatedHash, a.authorizations.Peek())
	}
	a.authorizations.Set([]model.Authorization{current, other})
	svc.terminateErr = errors.New("network")
	a.terminateAuthorization(other)
	for i := 0; i < 200 && len(a.authorizations.Peek()) == 1; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if len(a.authorizations.Peek()) != 2 {
		t.Fatalf("authorizations changed after failed terminate: %+v", a.authorizations.Peek())
	}
}

func TestPrivacyExceptions(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	contact := &model.Peer{
		Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, AccessHash: 99,
		Title: "Carol", IsContact: true, Sig: ui.NewSignal(0),
	}
	svc := &fakeService{ready: true, privacySettings: []model.PrivacySetting{
		{Key: "last_seen", Value: "contacts"},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(contact)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.loadPrivacy()
	for i := 0; i < 200 && (a.privacyLoading.Peek() || !a.privacyLoaded); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.privacyLoaded || a.privacyValues["last_seen"] != "contacts" {
		t.Fatalf("privacy not loaded: loaded=%v values=%+v", a.privacyLoaded, a.privacyValues)
	}
	a.openPrivacyExceptions("last_seen")
	if len(a.privacyExceptions.users) != 1 || !a.privacyExceptions.open.Peek() {
		t.Fatalf("privacy exception users = %+v open=%v", a.privacyExceptions.users, a.privacyExceptions.open.Peek())
	}
	a.privacyExceptions.allow[9].Set(true)
	a.savePrivacyExceptions()
	for i := 0; i < 200 && (len(svc.privacyAllow) == 0 || a.privacyExceptions.open.Peek()); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if len(svc.privacyAllow) != 1 || svc.privacyAllow[0].ID != 9 || svc.privacySetValue != "contacts" {
		t.Fatalf("privacy exceptions sent = %+v value=%q", svc.privacyAllow, svc.privacySetValue)
	}
	if a.privacyExceptions.open.Peek() {
		t.Fatal("privacy exceptions dialog did not close")
	}
}

func TestPrivacySettingsLoadAndSave(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, privacySettings: []model.PrivacySetting{
		{Key: "last_seen", Value: "contacts"},
		{Key: "profile_photo", Value: "everybody"},
	}}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	a.loadPrivacy()
	for i := 0; i < 200 && (a.privacyLoading.Peek() || !a.privacyLoaded); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if !a.privacyLoaded || a.privacyValues["last_seen"] != "contacts" || a.privacyValues["profile_photo"] != "everybody" {
		t.Fatalf("privacy values = %+v", a.privacyValues)
	}
	a.setPrivacy("last_seen", "nobody")
	for i := 0; i < 200 && svc.privacySetKey == ""; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if svc.privacySetKey != "last_seen" || svc.privacySetValue != "nobody" || a.privacyValues["last_seen"] != "nobody" {
		t.Fatalf("privacy save = %q %q values=%+v", svc.privacySetKey, svc.privacySetValue, a.privacyValues)
	}
	svc.privacySetErr = errors.New("network")
	a.setPrivacy("profile_photo", "nobody")
	for i := 0; i < 200 && a.privacyValues["profile_photo"] != "everybody"; i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.privacyValues["profile_photo"] != "everybody" {
		t.Fatalf("privacy not restored: %+v", a.privacyValues)
	}
}

func TestDataStorageCacheStatsAndClear(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true}
	store := &fakeStore{dbSize: 12345}
	a := newTestApp(&cfg, svc, Hooks{Store: store})
	a.paths.MediaDir = t.TempDir()
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := os.MkdirAll(a.paths.MediaDir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(a.paths.MediaDir, "cached-media")
	if err := os.WriteFile(path, []byte("mango"), 0o600); err != nil {
		t.Fatal(err)
	}
	if a.media == nil {
		t.Fatal("media store not initialized")
	}
	a.refreshCacheStats()
	for i := 0; i < 200 && (a.cacheScanning.Peek() || !a.cacheStatsLoaded); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.cacheMediaFiles.Peek() != 1 || a.cacheMediaBytes.Peek() != 5 || a.cacheDBBytes.Peek() != 12345 {
		t.Fatalf("cache stats = %d files, %d bytes, db %d", a.cacheMediaFiles.Peek(), a.cacheMediaBytes.Peek(), a.cacheDBBytes.Peek())
	}
	a.clearMediaCache()
	for i := 0; i < 200 && a.cacheScanning.Peek(); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.cacheMediaFiles.Peek() != 0 || a.cacheMediaBytes.Peek() != 0 {
		t.Fatalf("cache not cleared: %d files, %d bytes", a.cacheMediaFiles.Peek(), a.cacheMediaBytes.Peek())
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("media cache file still exists: %v", err)
	}
}

func TestMessageAppearanceSettings(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error { saved++; return nil }})
	ui.NewTester(a.View, 900, 640)
	a.setMessageFontScale(1.15)
	if cfg.MessageFontScale != 1.15 || a.messageFontScale.Peek() != 1.15 {
		t.Fatalf("font scale = %v %v", cfg.MessageFontScale, a.messageFontScale.Peek())
	}
	a.setMessageFontScale(2)
	if cfg.MessageFontScale != 1 || a.messageFontScale.Peek() != 1 {
		t.Fatalf("normalized font scale = %v %v", cfg.MessageFontScale, a.messageFontScale.Peek())
	}
	a.setMessageDensity("compact")
	if cfg.MessageDensity != "compact" || a.messageDensity.Peek() != "compact" {
		t.Fatalf("density = %q %q", cfg.MessageDensity, a.messageDensity.Peek())
	}
	a.setMessageDensity("other")
	if cfg.MessageDensity != "normal" || a.messageDensity.Peek() != "normal" {
		t.Fatalf("normalized density = %q %q", cfg.MessageDensity, a.messageDensity.Peek())
	}
	if saved == 0 {
		t.Fatal("settings were not saved")
	}
}

func TestCloudThemesApply(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{SaveConfig: func() error { saved++; return nil }})
	tt := ui.NewTester(a.View, 900, 700)
	a.openCloudThemes()
	if svc.themeLoads != 1 || !a.cloudThemesOpen.Peek() {
		t.Fatalf("theme loads = %d open=%v", svc.themeLoads, a.cloudThemesOpen.Peek())
	}
	a.OnThemes([]model.CloudTheme{
		{ID: 1, Title: "Night", Base: "night", Mode: "dark", Accent: 0xff5288c1, MessageColors: []int{0x5288c1, 0x2b5278}},
	})
	tt.Frame()
	if !tt.HasText("Night") {
		t.Fatalf("cloud theme missing: %v", tt.Texts())
	}
	if err := tt.Click("Night"); err != nil {
		t.Fatal(err)
	}
	if cfg.CloudThemeID != 1 || cfg.CloudThemeTitle != "Night" || cfg.CloudThemeMode != "dark" ||
		cfg.CloudAccent != 0xff5288c1 || len(cfg.CloudMessageColors) != 2 || cfg.Theme != "dark" || a.themeMode.Peek() != "dark" || saved == 0 {
		t.Fatalf("applied cloud theme = %+v mode=%q saved=%d", cfg, a.themeMode.Peek(), saved)
	}
	if a.cloudThemesOpen.Peek() {
		t.Fatal("cloud themes dialog did not close")
	}
}

func TestAnimatedStickerNativeRuntime(t *testing.T) {
	if err := tlottie.Available(); err != nil {
		t.Skipf("tlottie native library unavailable: %v", err)
	}
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	raw, err := os.ReadFile("../tgs/testdata/tiny.json")
	if err != nil {
		t.Fatal(err)
	}
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	svc := &fakeService{ready: true, self: self, download: compressed.Bytes()}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 700)
	m := model.NewMessage()
	m.ID = 21
	m.Peer = alice.Key
	m.From = alice.Key
	m.Date = time.Now()
	m.Media = model.Media{
		Kind:     model.MediaSticker,
		MimeType: "application/x-tgsticker",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 21, AccessHash: 1},
	}
	a.OnHistory(alice.Key, 0, []*model.Message{m}, true, false)
	tt.Frame()
	key := gifKey(m)
	deadline := time.Now().Add(3 * time.Second)
	for a.stickerRuntimes[key] == nil && time.Now().Before(deadline) {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	runtime := a.stickerRuntimes[key]
	if runtime == nil || runtime.video == nil {
		t.Fatalf("sticker runtime = %+v", runtime)
	}
	a.OnLoggedOut()
	if len(a.stickerRuntimes) != 0 {
		t.Fatal("sticker runtimes were not closed")
	}
}

func TestPollVoting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 700)
	poll := model.NewMessage()
	poll.ID = 30
	poll.Peer = alice.Key
	poll.From = alice.Key
	poll.Date = time.Now()
	poll.Media = model.Media{Kind: model.MediaPoll, Poll: &model.Poll{
		ID: 1, Question: "Lunch?", Total: 0,
		Answers: []model.PollAnswer{
			{Text: "Yes", Option: []byte("a")},
			{Text: "No", Option: []byte("b")},
		},
	}}
	multi := model.NewMessage()
	multi.ID = 31
	multi.Peer = alice.Key
	multi.From = alice.Key
	multi.Date = time.Now().Add(time.Second)
	multi.Media = model.Media{Kind: model.MediaPoll, Poll: &model.Poll{
		ID: 2, Question: "Pick", Multiple: true,
		Answers: []model.PollAnswer{
			{Text: "Alpha", Option: []byte("x")},
			{Text: "Beta", Option: []byte("y")},
		},
	}}
	a.OnHistory(alice.Key, 0, []*model.Message{poll, multi}, true, false)
	tt.Frame()
	if err := tt.Click("Yes"); err != nil {
		t.Fatal(err)
	}
	if svc.voteMsgID != 30 || len(svc.voteOptions) != 1 || string(svc.voteOptions[0]) != "a" {
		t.Fatalf("single vote = %d %q", svc.voteMsgID, svc.voteOptions)
	}
	if !poll.Media.Poll.Answers[0].Chosen || poll.Media.Poll.Answers[1].Chosen {
		t.Fatalf("optimistic chosen = %+v", poll.Media.Poll.Answers)
	}
	a.OnPollUpdate(alice.Key, 30, &model.Poll{
		Total: 10,
		Answers: []model.PollAnswer{
			{Option: []byte("a"), Voters: 7, Chosen: true},
			{Option: []byte("b"), Voters: 3},
		},
	})
	tt.Frame()
	if poll.Media.Poll.Total != 10 || poll.Media.Poll.Answers[0].Voters != 7 {
		t.Fatalf("poll update = %+v", poll.Media.Poll)
	}
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	svc.voteOptions = nil
	if err := tt.Click("Vote"); err != nil {
		t.Fatal(err)
	}
	if len(svc.voteOptions) != 2 {
		t.Fatalf("multiple vote options = %q", svc.voteOptions)
	}
}

func TestComposerHoverPopovers(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 900, 700)
	tt.Frame()
	if err := tt.Hover("Attach"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.attachOpen.Peek() || !tt.HasText("Photo or file") {
		t.Fatalf("attach hover = %v %v", a.attachOpen.Peek(), tt.Texts())
	}
	tt.MoveTo(ui.Point{X: 20, Y: 20})
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if a.attachOpen.Peek() {
		t.Fatal("attach panel stayed open after the pointer left")
	}
	if err := tt.Hover("Emoji"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.emojiOpen.Peek() {
		t.Fatalf("emoji hover did not open the panel: %v", tt.Texts())
	}
	a.CloseComposerPopovers()
	tt.Frame()
	if a.emojiOpen.Peek() || a.attachOpen.Peek() {
		t.Fatal("popovers stayed open after losing focus")
	}
}

func TestComposerUpEditsLastMessage(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	in := model.NewMessage()
	in.ID = 1
	in.Peer = alice.Key
	in.From = alice.Key
	in.Date = time.Now().Add(-time.Minute)
	in.Text = "incoming"
	out := model.NewMessage()
	out.ID = 2
	out.Peer = alice.Key
	out.From = self.Key
	out.Out = true
	out.State = model.StateRead
	out.Date = time.Now()
	out.Text = "outgoing"
	a.OnHistory(alice.Key, 0, []*model.Message{in, out}, true, false)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Focus("Message field"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if a.editing.Peek() != out || a.draft.Peek() != "outgoing" {
		t.Fatalf("up edit = %+v %q", a.editing.Peek(), a.draft.Peek())
	}
}

func TestMarkDialogUnread(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	d := model.NewDialog(alice)
	d.TopMessageID = 10
	d.ReadInboxMaxID = 10
	h := model.NewHistory(alice)
	h.ReadInboxMaxID = 10
	a.reg.Histories[alice.Key] = h
	a.reg.Dialogs = []*model.Dialog{d}
	a.markDialogUnread(d)
	if svc.unreadPeer != alice.Key || !svc.unreadState {
		t.Fatalf("service unread = %s %v", svc.unreadPeer, svc.unreadState)
	}
	if d.Unread != 1 || d.ReadInboxMaxID != 9 || h.ReadInboxMaxID != 9 {
		t.Fatalf("dialog read state = %d %d %d", d.Unread, d.ReadInboxMaxID, h.ReadInboxMaxID)
	}
}

func TestStartupSplashWhileRestoringSession(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	a := newTestApp(&cfg, &fakeService{ready: true, self: self}, Hooks{})
	a.SetStarting(true)
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if tt.HasText("Welcome to Græm") {
		t.Fatalf("startup showed the add-account page: %v", tt.Texts())
	}
	if !tt.HasText("Connecting…") {
		t.Fatalf("startup splash missing: %v", tt.Texts())
	}
	a.OnCached(self, []*model.Peer{self}, nil)
	tt.Frame()
	if a.starting.Peek() {
		t.Fatal("startup splash did not end")
	}
	if tt.HasText("Welcome to Græm") {
		t.Fatalf("cached startup showed the add-account page: %v", tt.Texts())
	}
}

func TestInfoSidebarResizesWindow(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	var deltas []int
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{ResizeMain: func(delta int) {
		deltas = append(deltas, delta)
	}})
	tt := ui.NewTester(a.View, 900, 600)
	tt.Frame()
	a.setInfoOpen(true)
	if !a.infoOpen.Peek() || len(deltas) != 1 || deltas[0] != theme.InfoWidth {
		t.Fatalf("open sidebar = %v %v", a.infoOpen.Peek(), deltas)
	}
	a.setInfoOpen(false)
	if a.infoOpen.Peek() || len(deltas) != 2 || deltas[1] != -theme.InfoWidth {
		t.Fatalf("close sidebar = %v %v", a.infoOpen.Peek(), deltas)
	}
}

func TestChatInfoDialogShowsDetails(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice", Username: "alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.openChat(alice.Key)
	tt.Frame()
	a.openChatInfoDialog()
	tt.Frame()
	if !a.infoDialogOpen.Peek() {
		t.Fatal("info dialog not open")
	}
	if !tt.HasText("Alice") || !tt.HasText("@alice") || !tt.HasText("Messages") {
		t.Fatalf("info dialog content = %v", tt.Texts())
	}
	a.infoDialogOpen.Set(false)
	tt.Frame()
	if a.infoDialogOpen.Peek() {
		t.Fatal("info dialog did not close")
	}
}

func TestComposerControlsCentered(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	tt := ui.NewTester(a.View, 800, 600)
	a.openChat(alice.Key)
	tt.Frame()
	labels := []string{"Attach", "Message field", "Emoji", "Send"}
	var middle float32
	for i, label := range labels {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("%s not found", label)
		}
		center := r.Y + r.H/2
		if i == 0 {
			middle = center
			continue
		}
		diff := center - middle
		if diff < 0 {
			diff = -diff
		}
		if diff > 2 {
			t.Fatalf("%s center %.1f differs from %.1f", label, center, middle)
		}
	}
}

func TestCloudBubbleContrast(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	cfg.CloudMessageColors = []int{0xe6f5d5, 0xf0f6d1}
	cfg.CloudThemeMode = "light"
	cfg.Theme = "light"
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	if _, ink, _, _, _ := a.bubbleColors(true); ink.R != 0 || ink.G != 0 || ink.B != 0 {
		t.Fatalf("pale cloud bubble ink = %v, want black", ink)
	}
	cfg.CloudMessageColors = []int{0x1f2a44, 0x2b5278}
	cfg.CloudThemeMode = "dark"
	cfg.Theme = "dark"
	if _, ink, _, _, _ := a.bubbleColors(true); ink.R != 255 || ink.G != 255 || ink.B != 255 {
		t.Fatalf("dark cloud bubble ink = %v, want white", ink)
	}
	cfg.CloudMessageColors = []int{0xe6f5d5, 0xf0f6d1}
	cfg.CloudThemeMode = "light"
	cfg.Theme = "dark"
	if _, ok := a.cloudMessageColors(); ok {
		t.Fatal("light cloud bubbles still active in the dark theme")
	}
	cfg.CloudVariants = []config.CloudVariant{
		{Base: "day", Mode: "light", Accent: 0xff29b071, MessageColors: []int{0xe6f5d5, 0xf0f6d1}},
		{Base: "night", Mode: "dark", Accent: 0xff5288c1, MessageColors: []int{0x2b5278, 0x1f2a44}},
	}
	if colors, ok := a.cloudMessageColors(); !ok || colors[0] != 0x2b5278 {
		t.Fatalf("dark cloud variant colors = %v %v", colors, ok)
	}
}

func TestCloudThemeKeepsDayAndNightVariants(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	tt := ui.NewTesterWith(a.View, 900, 700, ui.TesterOptions{Dark: true})
	a.openCloudThemes()
	a.OnThemes([]model.CloudTheme{{
		ID: 7, Title: "Day & Night", Base: "day", Mode: "light",
		Accent: 0xff29b071, MessageColors: []int{0xe6f5d5, 0xf0f6d1},
		Variants: []model.CloudThemeVariant{
			{Base: "day", Mode: "light", Accent: 0xff29b071, MessageColors: []int{0xe6f5d5, 0xf0f6d1}},
			{Base: "night", Mode: "dark", Accent: 0xff5288c1, MessageColors: []int{0x2b5278, 0x1f2a44}},
		},
	}})
	tt.Frame()
	if !tt.HasText("day · light / night · dark") {
		t.Fatalf("variants missing from theme row: %v", tt.Texts())
	}
	if err := tt.Click("Day & Night"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(cfg.CloudVariants) != 2 || cfg.Theme != "system" {
		t.Fatalf("applied variants = %+v theme=%q", cfg.CloudVariants, cfg.Theme)
	}
	if colors, ok := a.cloudMessageColors(); !ok || colors[0] != 0x2b5278 {
		t.Fatalf("dark variant colors = %v %v", colors, ok)
	}
	if _, ink, _, _, _ := a.bubbleColors(true); ink.R != 255 || ink.G != 255 || ink.B != 255 {
		t.Fatalf("dark variant ink = %v", ink)
	}
	if accent := a.ctx.Theme().Accent; accent.R != 0x52 || accent.G != 0x88 || accent.B != 0xc1 {
		t.Fatalf("dark cloud accent = %v", accent)
	}
}

func TestCloudThemeMigratesSelectedVariants(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	cfg.CloudThemeID = 7
	cfg.CloudThemeMode = "light"
	cfg.CloudMessageColors = []int{0xe6f5d5, 0xf0f6d1}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.OnReady(nil)
	if svc.themeLoads != 1 {
		t.Fatalf("theme loads = %d", svc.themeLoads)
	}
	a.OnThemes([]model.CloudTheme{{
		ID: 7, Title: "Day & Night", Base: "day", Mode: "light",
		Variants: []model.CloudThemeVariant{
			{Base: "day", Mode: "light", Accent: 0xff29b071, MessageColors: []int{0xe6f5d5, 0xf0f6d1}},
			{Base: "night", Mode: "dark", Accent: 0xff5288c1, MessageColors: []int{0x1f2a44, 0x2b5278}},
		},
	}})
	if len(cfg.CloudVariants) != 2 {
		t.Fatalf("migrated variants = %+v", cfg.CloudVariants)
	}
}

func TestInlineAudioReportsDownloadFailure(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	mira := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Mira"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(mira)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(mira)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(mira.Key))
	voice := model.NewMessage()
	voice.ID = 3
	voice.Peer = mira.Key
	voice.From = mira.Key
	voice.Media = model.Media{Kind: model.MediaVoice, Duration: 9, Location: model.MediaLocation{Kind: model.LocationDocument}}
	a.OnHistory(mira.Key, 0, []*model.Message{voice}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	a.toggleInlineAudio(voice, 0)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && a.inlineAudioErr.Peek() == "" {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	if a.inlineAudioErr.Peek() == "" || a.inlineAudioLoading.Peek() || a.inlineAudioPlaying.Peek() {
		t.Fatalf("inline audio state = %q loading=%v playing=%v", a.inlineAudioErr.Peek(), a.inlineAudioLoading.Peek(), a.inlineAudioPlaying.Peek())
	}
	a.stopInlineAudio()
	if a.inlineAudioKey.Peek() != "" {
		t.Fatal("inline audio did not stop")
	}
}

func TestSearchContextReturnsToLatest(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	tt := ui.NewTester(a.View, 800, 600)
	a.openGlobalSearch()
	a.searchQuery.Set("hello")
	a.submitSearch()
	result := model.NewMessage()
	result.ID = 42
	result.Peer = alice.Key
	result.From = alice.Key
	result.Date = time.Now()
	result.Text = "hello search result"
	a.OnSearchResults("hello", searchOptionsAll(), []*model.Message{result}, true, false)
	tt.Frame()
	if err := tt.Click("hello search result"); err != nil {
		t.Fatal(err)
	}
	before, after := model.NewMessage(), model.NewMessage()
	before.ID = 41
	before.Peer = alice.Key
	before.From = alice.Key
	before.Date = result.Date.Add(-time.Minute)
	before.Text = "before"
	after.ID = 43
	after.Peer = alice.Key
	after.From = alice.Key
	after.Date = result.Date.Add(time.Minute)
	after.Text = "after"
	a.OnHistoryAt(alice.Key, 0, []*model.Message{before, result, after}, result.ID)
	tt.Frame()
	if a.highlightPeer.Peek() != alice.Key || a.highlightQuery.Peek() != "hello" {
		t.Fatalf("highlight = %q %q", a.highlightPeer.Peek(), a.highlightQuery.Peek())
	}
	if !tt.HasText("Search results for \"hello\"") || !tt.HasText("Back to latest") {
		t.Fatalf("jump context banner missing: %v", tt.Texts())
	}
	loads := len(svc.historyLoads)
	if err := tt.Click("Back to latest"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.jumpContext.Peek() != "" || a.highlightQuery.Peek() != "" || a.highlightPeer.Peek() != "" {
		t.Fatalf("context after return = %q %q %q", a.jumpContext.Peek(), a.highlightPeer.Peek(), a.highlightQuery.Peek())
	}
	if len(svc.historyLoads) != loads+1 {
		t.Fatalf("latest reloads = %v", svc.historyLoads)
	}
}

func TestBubbleTailCorners(t *testing.T) {
	_, _, br, bl := bubbleCorners(model.GroupSingle, true)
	if br != 0 || bl != theme.BubbleRadius {
		t.Fatalf("outgoing single corners = %v %v", br, bl)
	}
	_, _, br, bl = bubbleCorners(model.GroupSingle, false)
	if bl != 0 || br != theme.BubbleRadius {
		t.Fatalf("incoming single corners = %v %v", br, bl)
	}
	_, _, br, bl = bubbleCorners(model.GroupMiddle, true)
	if br != theme.BubbleSmall || bl != theme.BubbleRadius {
		t.Fatalf("middle outgoing corners = %v %v", br, bl)
	}
}

func TestStickyDateFollowsScroll(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	mira := &model.Peer{Key: model.UserKey(9), Kind: model.PeerUser, ID: 9, Title: "Mira"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(mira)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(mira)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(mira.Key))
	now := time.Now()
	messages := make([]*model.Message, 0, 50)
	for i := 1; i <= 50; i++ {
		m := model.NewMessage()
		m.ID = i
		m.Peer = mira.Key
		m.From = mira.Key
		m.Date = now.AddDate(0, 0, -1).Add(time.Duration(i) * time.Minute)
		m.Text = "sticky date test"
		messages = append(messages, m)
	}
	a.OnHistory(mira.Key, 0, messages, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	h := a.reg.Histories[mira.Key]
	target := 0
	for i, row := range h.Rows {
		if row.Msg != nil && row.Msg.ID == 25 {
			target = i
			break
		}
	}
	a.msgList.ScrollTo(target, s.Center)
	for i := 0; i < 20 && a.stickyDate.Peek() == ""; i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if a.stickyDate.Peek() == "" {
		t.Fatal("sticky date is empty after scrolling")
	}
	a.msgList.ScrollTo(0, s.Start)
	for i := 0; i < 20 && a.stickyDate.Peek() != ""; i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if a.stickyDate.Peek() != "" {
		t.Fatalf("sticky date = %q with date row visible", a.stickyDate.Peek())
	}
}

func TestPACProxyFormSavesSettings(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, proxyMode: "system"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.settingsPage.Set("advanced")
	a.OpenSettings()
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Connection type"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Automatic (PAC)"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("PAC script URL") {
		t.Fatalf("PAC form missing: %v", tt.Texts())
	}
	a.proxyPACURL.Set("")
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.pacSource != "" || !tt.HasText(i18n.T("proxy.pacRequired")) {
		t.Fatalf("empty PAC source was saved: %q", svc.pacSource)
	}
	a.proxyPACURL.Set("https://example.com/proxy.pac")
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.pacSource != "https://example.com/proxy.pac" || a.proxyMode.Peek() != "pac" || a.proxyOpen.Peek() {
		t.Fatalf("PAC proxy = %+v mode=%q open=%v", svc, a.proxyMode.Peek(), a.proxyOpen.Peek())
	}
}

func TestStickerSetsLoadFromCacheOffline(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	stickers := []model.Sticker{{DocumentID: 11, AccessHash: 22, Emoji: "😺", MimeType: "application/x-tgsticker"}}
	storage := &fakeStore{
		stickerSets: []model.StickerSet{{ID: 5, AccessHash: 6, Title: "Cached", Count: 1}},
		stickerDocs: map[int64][]model.Sticker{5: stickers},
	}
	svc := &fakeService{ready: true, stickerErr: errors.New("offline")}
	a := newTestApp(&cfg, svc, Hooks{Store: storage})
	tt := ui.NewTester(a.View, 800, 600)
	a.openStickerTab()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (len(a.stickerSets.Peek()) == 0 || len(a.stickers.Peek()) == 0) {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	if len(a.stickerSets.Peek()) != 1 || len(a.stickers.Peek()) != 1 {
		t.Fatalf("cached sticker panel = %v %v", a.stickerSets.Peek(), a.stickers.Peek())
	}
	if a.stickerErr.Peek() != "" {
		t.Fatalf("offline error shown over cache: %q", a.stickerErr.Peek())
	}
}

func TestStickerSetsPersistFetchedData(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	set := model.StickerSet{ID: 9, AccessHash: 10, Title: "Network", Count: 1}
	stickers := []model.Sticker{{DocumentID: 12, AccessHash: 13, Emoji: "🐱", MimeType: "application/x-tgsticker"}}
	storage := &fakeStore{}
	svc := &fakeService{ready: true, stickerSets: []model.StickerSet{set}, stickerSetDocs: map[int64][]model.Sticker{set.ID: stickers}}
	a := newTestApp(&cfg, svc, Hooks{Store: storage})
	tt := ui.NewTester(a.View, 800, 600)
	a.openStickerTab()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && (len(storage.stickerSets) == 0 || len(storage.stickerDocs[set.ID]) == 0) {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	if len(storage.stickerSets) != 1 || storage.stickerSets[0].ID != set.ID || len(storage.stickerDocs[set.ID]) != 1 {
		t.Fatalf("persisted sticker cache = %v %v", storage.stickerSets, storage.stickerDocs)
	}
}

func TestDesktopShortcuts(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	d := model.NewDialog(alice)
	d.TopMessageID = 10
	d.ReadInboxMaxID = 10
	a.reg.Dialogs = []*model.Dialog{d}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	tt := ui.NewTester(a.View, 900, 640)
	a.selected.Set(string(alice.Key))
	out := model.NewMessage()
	out.ID = 9
	out.Peer = alice.Key
	out.From = self.Key
	out.Out = true
	out.Text = "outgoing"
	out.Date = time.Now()
	a.OnHistory(alice.Key, 0, []*model.Message{out}, true, false)
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyE)
	tt.Frame()
	if a.editing.Peek() != out || a.draft.Peek() != "outgoing" {
		t.Fatalf("Ctrl+E edit = %+v %q", a.editing.Peek(), a.draft.Peek())
	}
	a.cancelComposerMode()
	a.draft.Set("")
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyU)
	tt.Frame()
	if svc.unreadPeer != alice.Key || !svc.unreadState {
		t.Fatalf("Ctrl+Shift+U unread = %v %v", svc.unreadPeer, svc.unreadState)
	}
	tt.Key(ui.Ctrl, ui.KeyF)
	tt.Frame()
	if !a.searchOpen.Peek() || a.searchScope.Peek() != "chat" || a.searchPeer != alice.Key {
		t.Fatalf("Ctrl+F search = open=%v scope=%q peer=%q", a.searchOpen.Peek(), a.searchScope.Peek(), a.searchPeer)
	}
	a.closeGlobalSearch()
	if h := a.reg.Histories[alice.Key]; h != nil {
		h.Selecting = true
		h.Selected = map[int]bool{out.ID: true}
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if h.Selecting {
			t.Fatal("Escape did not clear message selection")
		}
	}
}

func TestMTProxyFormSavesSettings(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, proxyMode: "system"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.settingsPage.Set("advanced")
	a.OpenSettings()
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Connection type"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("MTProto proxy"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Secret") || !tt.HasText("Host") {
		t.Fatalf("MTProto form missing: %v", tt.Texts())
	}
	a.proxyMTHost.Set("mtproxy.example")
	a.proxyMTPort.Set("443")
	a.proxyMTSecret.Set("0123456789abcdef0123456789abcdef")
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if svc.mtHost != "mtproxy.example" || svc.mtPort != 443 || svc.mtSecret == "" ||
		a.proxyMode.Peek() != "mtproxy" || a.proxyOpen.Peek() {
		t.Fatalf("MTProto proxy = %+v mode=%q open=%v", svc, a.proxyMode.Peek(), a.proxyOpen.Peek())
	}
}

func TestSaveMessageToSavedMessages(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.saveMessagesToSaved(alice.Key, []int{5, 6})
	if len(svc.forwards) != 1 {
		t.Fatalf("forwards = %+v", svc.forwards)
	}
	got := svc.forwards[0]
	if got.to != self.Key || got.from != alice.Key || len(got.ids) != 2 || got.ids[0] != 5 || got.ids[1] != 6 {
		t.Fatalf("saved forward = %+v", got)
	}
}

func TestToggleReactionAppliesLocally(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	msg := model.NewMessage()
	msg.ID = 9
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Text = "react to me"
	a.toggleReaction(msg, "👍", 0)
	if svc.reactionPeer != alice.Key || svc.reactionMsgID != 9 || svc.reactionEmoji != "👍" {
		t.Fatalf("sent reaction = %v %d %q", svc.reactionPeer, svc.reactionMsgID, svc.reactionEmoji)
	}
	if len(msg.Reactions) != 1 || msg.Reactions[0].Count != 1 || !msg.Reactions[0].Chosen {
		t.Fatalf("reactions after add = %+v", msg.Reactions)
	}
	a.toggleReaction(msg, "👍", 0)
	if len(msg.Reactions) != 0 || svc.reactionEmoji != "" {
		t.Fatalf("reactions after remove = %+v sent=%q", msg.Reactions, svc.reactionEmoji)
	}
	a.toggleReaction(msg, "🔥", 0)
	a.toggleReaction(msg, "❤️", 0)
	if len(msg.Reactions) != 1 || msg.Reactions[0].Emoji != "❤️" || !msg.Reactions[0].Chosen || msg.Reactions[0].Count != 1 {
		t.Fatalf("reactions after switch = %+v", msg.Reactions)
	}
	a.toggleReaction(msg, "", 88)
	if len(msg.Reactions) != 1 || msg.Reactions[0].DocumentID != 88 || !msg.Reactions[0].Chosen || svc.reactionDocID != 88 {
		t.Fatalf("custom reaction = %+v doc=%d", msg.Reactions, svc.reactionDocID)
	}
	a.toggleReaction(msg, "", 88)
	if len(msg.Reactions) != 0 || svc.reactionDocID != 0 || svc.reactionEmoji != "" {
		t.Fatalf("custom reaction removal = %+v doc=%d emoji=%q", msg.Reactions, svc.reactionDocID, svc.reactionEmoji)
	}
}

func TestReactionUpdateReplacesChips(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{})
	a.reg.UpsertPeer(alice)
	msg := model.NewMessage()
	msg.ID = 4
	msg.Peer = alice.Key
	msg.From = alice.Key
	a.reg.Histories[alice.Key] = model.NewHistory(alice)
	a.reg.Histories[alice.Key].Messages = []*model.Message{msg}
	a.OnMessageReactions(alice.Key, 4, []model.MessageReaction{{Emoji: "🔥", Count: 3, Chosen: true}})
	if len(msg.Reactions) != 1 || msg.Reactions[0].Count != 3 || !msg.Reactions[0].Chosen {
		t.Fatalf("reaction update = %+v", msg.Reactions)
	}
}

func TestCustomEmojiReactionLoadsDocument(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, emojiDocs: []model.Sticker{{
		DocumentID: 88, MimeType: "application/x-tgsticker", Emoji: "🐱",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 88},
	}}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	a.ensureCustomEmoji(88)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := a.customEmoji[88]; ok {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if len(svc.emojiIDs) != 1 || svc.emojiIDs[0] != 88 {
		t.Fatalf("custom emoji request = %v", svc.emojiIDs)
	}
	if sticker, ok := a.customEmoji[88]; !ok || sticker.MimeType != "application/x-tgsticker" {
		t.Fatalf("custom emoji cache = %+v", a.customEmoji)
	}
}

func TestReactionListDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{
		ready: true, self: self,
		reactionUsers: []model.ReactionUser{{Peer: alice, Emoji: "❤️", Date: time.Now()}},
	}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.selected.Set(string(alice.Key))
	msg := model.NewMessage()
	msg.ID = 7
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Text = "reactions"
	msg.Reactions = []model.MessageReaction{{Emoji: "❤️", Count: 1}}
	a.reg.Histories[alice.Key] = model.NewHistory(alice)
	a.reg.Histories[alice.Key].Messages = []*model.Message{msg}
	tt := ui.NewTester(a.View, 800, 600)
	a.openReactionList(msg)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && a.reactionLoading.Peek() {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	tt.Frame()
	if svc.reactionUsersMsgID != 7 || svc.reactionUsersPeer != alice || !tt.HasText("Alice") {
		t.Fatalf("reaction list = peer=%v id=%d texts=%v", svc.reactionUsersPeer, svc.reactionUsersMsgID, tt.Texts())
	}
	if !a.reactionOpen.Peek() {
		t.Fatal("reaction list dialog closed")
	}
	a.closeReactionList()
}

func TestScheduledMediaReplacement(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	msg := model.NewMessage()
	msg.ID = 21
	msg.Peer = alice.Key
	msg.From = self.Key
	msg.Out = true
	msg.Date = time.Now().Add(time.Hour)
	msg.Media = model.Media{Kind: model.MediaPhoto, FileName: "old.jpg"}
	a.scheduledPeer = alice.Key
	a.scheduledMsgs.Set([]*model.Message{msg})
	a.openReschedule(msg)
	if a.scheduleExistingID != 21 || a.scheduleExistingMedia != model.MediaPhoto || a.scheduleExistingName != "old.jpg" {
		t.Fatalf("reschedule media = %d %v %q", a.scheduleExistingID, a.scheduleExistingMedia, a.scheduleExistingName)
	}
	a.scheduleMediaPath = "/tmp/new.jpg"
	a.scheduleMediaName = "new.jpg"
	a.scheduleText.Set("")
	a.scheduleDate.Set(time.Now().Add(2 * time.Hour))
	a.saveSchedule()
	if svc.replacedMedia == nil || svc.replacedMedia.id != 21 || svc.replacedMedia.path != "/tmp/new.jpg" ||
		svc.replacedMedia.caption != "" || svc.replacedMedia.repeat != 0 {
		t.Fatalf("replaced media = %+v", svc.replacedMedia)
	}
	if a.scheduleOpen.Peek() {
		t.Fatal("schedule dialog stayed open")
	}
}

func TestMarkActiveChatReadClearsUnreadReactions(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(alice)
	d := model.NewDialog(alice)
	d.TopMessageID = 10
	d.ReadInboxMaxID = 10
	d.UnreadReactions = 2
	a.reg.Dialogs = []*model.Dialog{d}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	h := model.NewHistory(alice)
	h.Messages = []*model.Message{func() *model.Message {
		m := model.NewMessage()
		m.ID = 10
		m.Peer = alice.Key
		m.From = alice.Key
		m.Text = "hello"
		return m
	}()}
	h.Rebuild()
	a.reg.Histories[alice.Key] = h
	a.selected.Set(string(alice.Key))
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	a.markActiveChatRead()
	if svc.readReactionPeer != alice.Key || d.UnreadReactions != 0 {
		t.Fatalf("read reactions = %q %d", svc.readReactionPeer, d.UnreadReactions)
	}
}

func TestCustomEmojiCacheUsedOffline(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	storage := &fakeStore{emojiDocs: map[int64]model.Sticker{77: {
		DocumentID: 77, MimeType: "application/x-tgsticker", Emoji: "🔥",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 77},
	}}}
	svc := &fakeService{ready: true, emojiErr: errors.New("offline")}
	a := newTestApp(&cfg, svc, Hooks{Store: storage})
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	a.ensureCustomEmoji(77)
	for i := 0; i < 200; i++ {
		if _, ok := a.customEmoji[77]; ok {
			break
		}
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if sticker, ok := a.customEmoji[77]; !ok || sticker.MimeType != "application/x-tgsticker" {
		t.Fatalf("cached custom emoji = %+v", a.customEmoji)
	}
	if len(svc.emojiIDs) != 0 {
		t.Fatalf("network custom emoji loaded despite cache: %v", svc.emojiIDs)
	}
}

func TestInlineCustomEmojiRequestsDocument(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, emojiDocs: []model.Sticker{{
		DocumentID: 88, MimeType: "application/x-tgsticker", Emoji: "😺",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 88},
	}}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	msg := model.NewMessage()
	msg.ID = 1
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Text = "hi 😺"
	msg.Entities = []model.Entity{{Kind: model.EntityCustomEmoji, Offset: 3, Length: 2, UserID: 88}}
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && len(svc.emojiIDs) == 0 {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	if len(svc.emojiIDs) != 1 || svc.emojiIDs[0] != 88 {
		t.Fatalf("inline custom emoji request = %v", svc.emojiIDs)
	}
}

func TestCustomEmojiDoesNotCreateVideoRuntimes(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, emojiDocs: []model.Sticker{{
		DocumentID: 88, MimeType: "application/x-tgsticker", Emoji: "😺",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 88},
	}}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.selected.Set(string(alice.Key))
	msg := model.NewMessage()
	msg.ID = 1
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Text = "hi 😺"
	msg.Entities = []model.Entity{{Kind: model.EntityCustomEmoji, Offset: 3, Length: 2, UserID: 88}}
	msg.Reactions = []model.MessageReaction{{DocumentID: 88, Count: 1}}
	a.OnHistory(alice.Key, 0, []*model.Message{msg}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if len(a.customEmoji) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if len(a.stickerRuntimes) != 0 {
		t.Fatalf("custom emoji created video runtimes: %d", len(a.stickerRuntimes))
	}
}

func TestSwitchChatsWithCustomEmojiDoesNotHang(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	bob := &model.Peer{Key: model.UserKey(8), Kind: model.PeerUser, ID: 8, Title: "Bob"}
	svc := &fakeService{ready: true, self: self, emojiDocs: []model.Sticker{{
		DocumentID: 88, MimeType: "image/png", Emoji: "😺",
		Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: 88},
	}}}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.UpsertPeer(bob)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice), model.NewDialog(bob)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	newMsg := func(peer *model.Peer, id int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = peer.Key
		m.From = peer.Key
		m.Text = "hi 😺"
		m.Entities = []model.Entity{{Kind: model.EntityCustomEmoji, Offset: 3, Length: 2, UserID: 88}}
		m.Reactions = []model.MessageReaction{{DocumentID: 88, Count: 1}}
		return m
	}
	a.OnHistory(alice.Key, 0, []*model.Message{newMsg(alice, 1)}, true, false)
	a.OnHistory(bob.Key, 0, []*model.Message{newMsg(bob, 2)}, true, false)
	tt := ui.NewTester(a.View, 800, 600)
	for i := 0; i < 10; i++ {
		a.openChat(alice.Key)
		tt.Frame()
		a.openChat(bob.Key)
		tt.Frame()
	}
	if len(a.stickerRuntimes) != 0 {
		t.Fatalf("custom emoji switch created video runtimes: %d", len(a.stickerRuntimes))
	}
}

func TestProxyLinkImport(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	svc := &fakeService{ready: true, proxyMode: "system"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.screen.Set(ScreenMain)
	a.ready.Set(true)
	a.settingsPage.Set("advanced")
	a.OpenSettings()
	tt := ui.NewTester(a.View, 900, 640)
	tt.Frame()
	if err := tt.Click("Connection type"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Import link or QR"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	a.proxyImportText.Set("https://t.me/socks?server=proxy.example&port=1081&user=u&pass=p")
	tt.Frame()
	if err := tt.Click("Import"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.proxyChoice.Peek() != "manual" || a.proxyHost.Peek() != "proxy.example" ||
		a.proxyPort.Peek() != "1081" || a.proxyUser.Peek() != "u" || a.proxyPass.Peek() != "p" || a.proxyImportOpen.Peek() {
		t.Fatalf("imported manual proxy = %q %q %q %q %q open=%v", a.proxyChoice.Peek(), a.proxyHost.Peek(), a.proxyPort.Peek(), a.proxyUser.Peek(), a.proxyPass.Peek(), a.proxyImportOpen.Peek())
	}
	a.proxyImportText.Set("https://t.me/proxy?server=mtproxy.example&port=443&secret=dd0123456789abcdef0123456789abcdef")
	a.applyProxyImport()
	if a.proxyChoice.Peek() != "mtproxy" || a.proxyMTHost.Peek() != "mtproxy.example" || a.proxyMTSecret.Peek() == "" {
		t.Fatalf("imported MTProto proxy = %q %q", a.proxyChoice.Peek(), a.proxyMTHost.Peek())
	}
}

func TestStickerSearchShowsResults(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	results := []model.Sticker{{DocumentID: 501, AccessHash: 502, Emoji: "🐱", MimeType: "image/webp"}}
	svc := &fakeService{ready: true, stickerSearchResults: results}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 800, 600)
	a.openStickerTab()
	a.stickerSearch.Set("cat")
	a.stickerSearchChanged("cat")
	for i := 0; i < 200 && (svc.stickerSearchQuery == "" || a.stickerSearching.Peek()); i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if svc.stickerSearchQuery != "cat" {
		t.Fatalf("sticker search query = %q", svc.stickerSearchQuery)
	}
	if a.stickerSearching.Peek() || len(a.stickerSearchDocs.Peek()) != 1 || a.stickerSearchDocs.Peek()[0].DocumentID != 501 {
		t.Fatalf("sticker search state = searching=%v docs=%+v", a.stickerSearching.Peek(), a.stickerSearchDocs.Peek())
	}
}

func TestSavedGifsPanel(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	gifs := []model.Sticker{{DocumentID: 601, AccessHash: 602, MimeType: "video/mp4"}}
	svc := &fakeService{ready: true, savedGifs: gifs}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 800, 600)
	a.emojiOpen.Set(true)
	a.openGifTab()
	for i := 0; i < 200 && (a.savedGifsLoading.Peek() || len(a.savedGifs.Peek()) == 0); i++ {
		tt.Advance(10 * time.Millisecond)
		tt.Frame()
	}
	if a.emojiTab.Peek() != "gifs" || a.savedGifsLoading.Peek() || len(a.savedGifs.Peek()) != 1 || a.savedGifs.Peek()[0].DocumentID != 601 {
		t.Fatalf("gif panel state = tab=%q loading=%v gifs=%+v", a.emojiTab.Peek(), a.savedGifsLoading.Peek(), a.savedGifs.Peek())
	}
	tt.Frame()
}

func TestRemoveSavedGif(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	gif := model.Sticker{DocumentID: 701, AccessHash: 702, MimeType: "video/mp4"}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 800, 600)
	a.savedGifsFetched = true
	a.savedGifs.Set([]model.Sticker{gif, {DocumentID: 703, AccessHash: 704}})
	a.removeSavedGif(gif)
	for i := 0; i < 200 && svc.removedGif.DocumentID == 0; i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if svc.removedGif.DocumentID != 701 || len(a.savedGifs.Peek()) != 1 || a.savedGifs.Peek()[0].DocumentID != 703 {
		t.Fatalf("removed gif = %+v, remaining = %+v", svc.removedGif, a.savedGifs.Peek())
	}
	svc.removeGifErr = errors.New("network")
	a.savedGifs.Set([]model.Sticker{gif})
	a.removeSavedGif(gif)
	for i := 0; i < 200 && len(a.savedGifs.Peek()) == 0; i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if len(a.savedGifs.Peek()) != 1 || a.savedGifs.Peek()[0].DocumentID != 701 {
		t.Fatalf("gif not restored after error: %+v", a.savedGifs.Peek())
	}
}

func TestUninstallStickerSet(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	first := model.StickerSet{ID: 1, AccessHash: 11, Title: "Cats", Count: 2}
	second := model.StickerSet{ID: 2, AccessHash: 22, Title: "Dogs", Count: 1}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	tt := ui.NewTester(a.View, 800, 600)
	tt.Frame()
	a.stickerSetsFetched = true
	a.stickerSets.Set([]model.StickerSet{first, second})
	a.stickerSetIndex.Set(0)
	a.stickerCache[first.ID] = []model.Sticker{{DocumentID: 101}}
	a.uninstallStickerSet(first, 0)
	for i := 0; i < 200 && svc.uninstalledSet.ID == 0; i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if svc.uninstalledSet.ID != 1 || len(a.stickerSets.Peek()) != 1 || a.stickerSets.Peek()[0].ID != 2 {
		t.Fatalf("uninstalled set = %+v, remaining = %+v", svc.uninstalledSet, a.stickerSets.Peek())
	}
	svc.uninstallSetErr = errors.New("network")
	a.stickerSets.Set([]model.StickerSet{second})
	a.uninstallStickerSet(second, 0)
	for i := 0; i < 200 && len(a.stickerSets.Peek()) == 0; i++ {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if len(a.stickerSets.Peek()) != 1 || a.stickerSets.Peek()[0].ID != 2 {
		t.Fatalf("sticker set not restored after error: %+v", a.stickerSets.Peek())
	}
}

func TestMessageTranslationDialog(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	cfg.Language = "en"
	cfg.TranslateLanguage = "ru"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, translation: "Hello, how are you?"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.reg.Histories[alice.Key] = model.NewHistory(alice)
	a.selected.Set(string(alice.Key))
	msg := model.NewMessage()
	msg.ID = 7
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Text = "Привет, как дела?"
	a.reg.Histories[alice.Key].Messages = []*model.Message{msg}
	tt := ui.NewTester(a.View, 800, 600)
	a.openTranslation(msg)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && a.translationLoading.Peek() {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	tt.Frame()
	if svc.translatedPeer != alice || svc.translatedMsgID != 7 || svc.translatedLang != "ru" {
		t.Fatalf("translation request = %v %d %q", svc.translatedPeer, svc.translatedMsgID, svc.translatedLang)
	}
	if !a.translationOpen.Peek() || !tt.HasText("Hello, how are you?") {
		t.Fatalf("translation dialog = open=%v texts=%v", a.translationOpen.Peek(), tt.Texts())
	}
	a.closeTranslation()
}

func TestInlineTranslationToggle(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	self := &model.Peer{Key: model.UserKey(1), Kind: model.PeerUser, ID: 1, Title: "You", IsSelf: true}
	alice := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice"}
	svc := &fakeService{ready: true, self: self, translation: "Hello, how are you?"}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(self)
	a.reg.UpsertPeer(alice)
	a.reg.Self = self
	a.reg.Dialogs = []*model.Dialog{model.NewDialog(alice)}
	a.reg.DialogsSig.Set(a.reg.Dialogs)
	a.OnReady(self)
	a.reg.Histories[alice.Key] = model.NewHistory(alice)
	a.selected.Set(string(alice.Key))
	msg := model.NewMessage()
	msg.ID = 7
	msg.Peer = alice.Key
	msg.From = alice.Key
	msg.Text = "Привет, как дела?"
	a.reg.Histories[alice.Key].Messages = []*model.Message{msg}
	tt := ui.NewTester(a.View, 800, 600)
	a.translateInline(msg)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && msg.Translation == "" {
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	tt.Frame()
	if msg.Translation != "Hello, how are you?" || !msg.ShowTranslation || !tt.HasText("Hello, how are you?") {
		t.Fatalf("inline translation = %q show=%v texts=%v", msg.Translation, msg.ShowTranslation, tt.Texts())
	}
	a.translateInline(msg)
	tt.Frame()
	if msg.ShowTranslation {
		t.Fatal("inline translation did not hide")
	}
}

func TestAudioQueueForHistory(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	peer := &model.Peer{Key: model.UserKey(7), Kind: model.PeerUser, ID: 7, Title: "Alice", Sig: ui.NewSignal(0)}
	svc := &fakeService{ready: true}
	a := newTestApp(&cfg, svc, Hooks{})
	a.reg.UpsertPeer(peer)
	audioMessage := func(id int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Peer = peer.Key
		m.Media = model.Media{Kind: model.MediaAudio, Location: model.MediaLocation{Kind: model.LocationDocument, PhotoID: int64(id)}}
		return m
	}
	photo := model.NewMessage()
	photo.ID = 99
	photo.Peer = peer.Key
	photo.Media = model.Media{Kind: model.MediaPhoto}
	a.OnHistory(peer.Key, 0, []*model.Message{audioMessage(1), photo, audioMessage(2)}, true, false)
	queue := a.audioQueueFor(a.reg.Histories[peer.Key].Messages[0])
	if len(queue) != 2 || audioQueueIndex(queue, queue[1]) != 1 {
		t.Fatalf("audio queue = %+v", queue)
	}
}

func TestAudioSpeedSetting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error {
		saved++
		return nil
	}})
	a.setAudioSpeed(1.5)
	if a.audioSpeed.Peek() != 1.5 || cfg.AudioSpeed != 1.5 || saved != 1 {
		t.Fatalf("audio speed = %v cfg=%v saves=%d", a.audioSpeed.Peek(), cfg.AudioSpeed, saved)
	}
	a.setAudioSpeed(3)
	if a.audioSpeed.Peek() != 1 || cfg.AudioSpeed != 1 {
		t.Fatalf("invalid audio speed = %v cfg=%v", a.audioSpeed.Peek(), cfg.AudioSpeed)
	}
}

func TestVolumeSetting(t *testing.T) {
	cfg := config.Default()
	cfg.APIID = 1
	cfg.APIHash = "x"
	saved := 0
	a := newTestApp(&cfg, &fakeService{ready: true}, Hooks{SaveConfig: func() error {
		saved++
		return nil
	}})
	a.setVolume(0.5)
	if a.volume.Peek() != 0.5 || cfg.Volume != 0.5 || saved != 1 {
		t.Fatalf("volume = %v cfg=%v saves=%d", a.volume.Peek(), cfg.Volume, saved)
	}
	a.setVolume(2)
	if a.volume.Peek() != 1 || cfg.Volume != 1 {
		t.Fatalf("clamped volume = %v cfg=%v", a.volume.Peek(), cfg.Volume)
	}
	a.setVolume(-1)
	if a.volume.Peek() != 0 || cfg.Volume != 0 {
		t.Fatalf("muted volume = %v cfg=%v", a.volume.Peek(), cfg.Volume)
	}
	if volumeLabel(0.75) != "75%" {
		t.Fatalf("volume label = %q", volumeLabel(0.75))
	}
}

func TestPhotoDisplaySize(t *testing.T) {
	cases := []struct {
		name         string
		w, h         int
		maxW, maxH   float32
		minW, minH   float32
		wantW, wantH float32
	}{
		{"landscape", 960, 640, 430, 430, 200, 100, 430, 430 * 640.0 / 960.0},
		{"tiny", 80, 80, 430, 430, 200, 100, 200, 100},
		{"portrait", 100, 1000, 430, 430, 200, 100, 200, 430},
		{"bounded", 960, 640, 300, 200, 0, 0, 300, 200},
	}
	for _, tc := range cases {
		gotW, gotH := photoDisplaySize(model.Media{Width: tc.w, Height: tc.h}, tc.maxW, tc.maxH, tc.minW, tc.minH)
		if absf(gotW-tc.wantW) > 0.5 || absf(gotH-tc.wantH) > 0.5 {
			t.Errorf("%s: size = %.2f x %.2f, want %.2f x %.2f", tc.name, gotW, gotH, tc.wantW, tc.wantH)
		}
	}
}

func TestPhotoCaptionMinWidth(t *testing.T) {
	if got := photoCaptionMinWidth(""); got != 0 {
		t.Fatalf("empty caption width = %v", got)
	}
	if got := photoCaptionMinWidth("short"); got != 200 {
		t.Fatalf("short caption width = %v", got)
	}
	long := strings.Repeat("wide caption ", 20)
	if got := photoCaptionMinWidth(long); got != theme.BubbleContentMaxWidth {
		t.Fatalf("long caption width = %v", got)
	}
	if theme.BubbleContentMaxWidth+2*theme.BubblePadX != theme.BubbleMaxWidth {
		t.Fatalf("bubble content width %v does not fit max width %v", theme.BubbleContentMaxWidth, theme.BubbleMaxWidth)
	}
}

func TestAlbumLayoutsStayInBounds(t *testing.T) {
	message := func(id, w, h int) *model.Message {
		m := model.NewMessage()
		m.ID = id
		m.Media = model.Media{Kind: model.MediaPhoto, Width: w, Height: h}
		return m
	}
	for count := 2; count <= 10; count++ {
		messages := make([]*model.Message, 0, count)
		for i := 0; i < count; i++ {
			messages = append(messages, message(i+1, 960, 640))
		}
		layouts, height := albumLayouts(messages, 430)
		if len(layouts) != count || height <= 0 {
			t.Fatalf("%d album layouts = %d height %v", count, len(layouts), height)
		}
		for _, layout := range layouts {
			if layout.x < 0 || layout.y < 0 || layout.w <= 0 || layout.h <= 0 ||
				layout.x+layout.w > 430.5 || layout.y+layout.h > height+0.5 {
				t.Fatalf("%d album layout out of bounds: %+v height=%v", count, layout, height)
			}
		}
	}
}
