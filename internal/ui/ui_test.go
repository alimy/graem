package appui

import (
	"testing"
	"time"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/model"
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
	opts model.ForwardOptions
}

type fakeService struct {
	ready                    bool
	self                     *model.Peer
	qrStarted                bool
	resendCodes              int
	phone                    string
	code                     string
	password                 string
	first                    string
	last                     string
	sent                     []string
	silentSent               []bool
	sentEntities             [][]model.Entity
	sentEffect               int64
	effects                  []model.MessageEffect
	effectsErr               error
	transferPeer             model.PeerKey
	transferMember           model.PeerKey
	transferPassword         string
	transferErr              error
	stats                    *model.ChannelStats
	statsPeers               []*model.Peer
	statsErr                 error
	statsPeer                model.PeerKey
	qrText                   string
	qrErr                    error
	boosts                   *model.ChannelBoosts
	boostsErr                error
	boostsPeer               model.PeerKey
	sponsored                *model.SponsoredMessages
	sponsoredErr             error
	reactionNotify           model.ReactionNotifySettings
	reactionNotifyErr        error
	reactionNotifySaves      []model.ReactionNotifySettings
	notifyDefaults           model.NotifyDefaults
	notifyDefaultsErr        error
	notifyDefaultsSaved      []model.NotifyDefaultSave
	contentSettings          model.ContentSettings
	contentSettingsErr       error
	contentSettingsSaved     []bool
	sponsoredPeer            model.PeerKey
	sponsoredViewed          [][]byte
	sponsoredClicked         [][]byte
	related                  []*model.Peer
	relatedErr               error
	relatedPeer              model.PeerKey
	relatedKind              string
	storyViews               *model.StoryViews
	storyViewsPeers          []*model.Peer
	storyViewsErr            error
	storyViewsPeer           model.PeerKey
	storyViewsID             int
	storyActionPeer          model.PeerKey
	storyActionID            int
	storyLink                string
	storyReportReason        string
	storyHidden              bool
	storyActionErr           error
	restricted               []*model.Peer
	restrictedErr            error
	restrictedPeer           model.PeerKey
	commentsData             *model.Comments
	commentsPeers            []*model.Peer
	commentsErr              error
	commentsPeer             model.PeerKey
	commentsID               int
	folderRulesID            int
	folderRules              model.FolderFilters
	closeFriends             []int64
	closeFriendsErr          error
	websites                 []model.WebAuthorization
	websitesErr              error
	terminatedWebHash        int64
	terminatedAllWebsites    bool
	pinnedList               []*model.Message
	pinnedListPeers          []*model.Peer
	pinnedListErr            error
	pinnedListPeer           model.PeerKey
	unpinnedAllPeer          model.PeerKey
	unpinAllErr              error
	transcribePeer           model.PeerKey
	transcribeMsgID          int
	transcribeText           string
	transcribeErr            error
	aiText                   string
	aiProofread              bool
	aiEmojify                bool
	aiTones                  []model.AIComposeTone
	aiTonesErr               error
	aiToneText               string
	aiToneErr                error
	aiToneSaved              []model.AIComposeTone
	aiStyleText              string
	aiStyleErr               error
	aiStyleSaved             []model.AIComposeStyle
	aiChatStylePeer          model.PeerKey
	aiChatStyle              *model.AIComposeStyle
	aiChatStyleErr           error
	aiToneCreated            model.AIComposeTone
	aiToneCreateErr          error
	aiToneCreateTitle        string
	aiToneCreatePrompt       string
	aiToneDeleted            model.AIComposeTone
	aiToneDeleteErr          error
	aiTranslate              string
	aiResult                 string
	aiErr                    error
	summaryPeer              model.PeerKey
	summaryMsgID             int
	summaryText              string
	summaryErr               error
	unbanPeer                model.PeerKey
	unbanMember              model.PeerKey
	unbanErr                 error
	audioPeer                model.PeerKey
	audioPath                string
	audioCaption             string
	uploadPeer               model.PeerKey
	uploadPath               string
	uploadCaption            string
	uploadSpoiler            bool
	files                    []string
	historyLoads             []model.PeerKey
	fullPeerLoads            []model.PeerKey
	historyTopics            []int
	historyAt                []searchTarget
	topicLoads               []model.PeerKey
	createdTopicPeer         model.PeerKey
	createdTopicTitle        string
	createdTopicColor        int
	sentTopics               []int
	searches                 []string
	searchFilters            []model.SearchFilter
	searchOptions            []model.SearchOptions
	chatSearchOptions        []model.SearchOptions
	searchesMore             []string
	chatSearches             []chatSearch
	chatSearchesMore         []chatSearch
	forwards                 []forwardedMessage
	profileFirst             string
	profileLast              string
	profileBio               string
	profileUsername          string
	blockedPeer              model.PeerKey
	blockedValue             bool
	blockCalls               int
	reportedPeer             model.PeerKey
	sponsoredReportRandomID  []byte
	sponsoredReportOption    []byte
	sponsoredReportCalls     int
	sponsoredReportResult    *model.SponsoredReportResult
	sponsoredReportErr       error
	reportErr                error
	callStartedPeer          model.PeerKey
	callAccepted             bool
	callRejected             bool
	callEnded                bool
	deletedPasskey           string
	deletePasskeyErr         error
	storyReactionPeer        model.PeerKey
	storyReactionID          int
	storyReactionEmoji       string
	storyReactionErr         error
	storyPostedPeer          model.PeerKey
	storyPostedPath          string
	storyPostedCaption       string
	storyPostedPinned        bool
	storyPostedPrivacy       string
	storyPostedSelected      []*model.Peer
	storyPostedAreas         []model.StoryArea
	pollVoters               []model.PollVoter
	pollVotersErr            error
	pollVotersPeer           model.PeerKey
	pollVotersMsgID          int
	pollVotersOption         []byte
	reorderedStickerIDs      []int64
	reorderStickerErr        error
	topicRenamePeer          model.PeerKey
	topicRenameID            int
	topicRenameTitle         string
	topicClosedID            int
	topicClosedValue         bool
	topicPinnedID            int
	topicPinnedValue         bool
	topicActionErr           error
	inlinePages              []*model.InlineResults
	inlinePageOffsets        []string
	folderInvite             *model.FolderInvite
	folderInviteCheckPeers   []*model.Peer
	folderInviteCheckErr     error
	folderInviteJoinSlug     string
	folderInviteJoinPeers    []model.PeerKey
	folderInviteJoinErr      error
	callRatingPeer           model.PeerKey
	callRatingValue          int
	callRatingComment        string
	callRatingErr            error
	folderLinks              []model.FolderLink
	folderLinksErr           error
	folderLinksID            int
	folderLinkDeleteID       int
	folderLinkDeleteSlug     string
	folderLinkDeleteErr      error
	folderInviteURL          string
	folderInviteErr          error
	folderInviteID           int
	folderInvitePeers        []model.PeerKey
	availableReactions       []string
	availableReactionsErr    error
	invitedMembersPeer       model.PeerKey
	invitedMembers           []model.PeerKey
	invitedMembersErr        error
	invitedMemberPeer        model.PeerKey
	invitedMemberUsername    string
	invitedMemberUsernames   []string
	inviteMemberErr          error
	inviteMemberFail         map[string]bool
	restrictedMemberPeer     model.PeerKey
	restrictedMemberKey      model.PeerKey
	restrictUntil            time.Time
	restrictMemberErr        error
	storyPostErr             error
	peerStories              []*model.Message
	peerStoriesErr           error
	peerStoriesPeer          model.PeerKey
	archiveStories           []*model.Message
	archiveErr               error
	archivePeer              model.PeerKey
	archiveOffset            int
	deletedStoriesPeer       model.PeerKey
	deletedStoryIDs          []int
	deleteStoriesErr         error
	readStoryPeer            model.PeerKey
	readStoryID              int
	pinnedStoryPeer          model.PeerKey
	pinnedStoryID            int
	pinnedStoryValue         bool
	starsState               model.StarsState
	starsErr                 error
	botButtonPeer            model.PeerKey
	botButtonMsgID           int
	botButtonData            []byte
	botButtonMessage         string
	botButtonURL             string
	botButtonErr             error
	businessLinks            []model.BusinessLink
	businessErr              error
	createdBusinessTitle     string
	createdBusinessMsg       string
	deletedBusinessLink      string
	globalTTL                int
	globalTTLErr             error
	groupPerms               model.GroupPermissions
	groupSlow                int
	groupSettingsErr         error
	savedGroupPerms          model.GroupPermissions
	savedGroupPeer           model.PeerKey
	savedSlowPeer            model.PeerKey
	savedSlowSeconds         int
	adminLogEvents           []model.AdminLogEvent
	adminLogPeers            []*model.Peer
	adminLogErr              error
	adminLogQuery            string
	adminLogPeer             model.PeerKey
	loadBlockedCalls         int
	checkedUsername          string
	usernameTaken            bool
	usernameCheckErr         error
	profilePhoto             string
	scheduledText            string
	scheduledWhen            time.Time
	scheduledReply           int
	scheduledRepeat          int
	editedScheduledID        int
	editedScheduledText      string
	editedScheduledWhen      time.Time
	editedScheduledRepeat    int
	scheduledLoads           []model.PeerKey
	deletedScheduled         []int
	sentScheduled            []int
	editedPeer               model.PeerKey
	reactionPeer             model.PeerKey
	reactionMsgID            int
	reactionEmoji            string
	reactionDocID            int64
	readReactionPeer         model.PeerKey
	readReactionTopic        int
	emojiIDs                 []int64
	emojiDocs                []model.Sticker
	emojiErr                 error
	reactionUsers            []model.ReactionUser
	reactionErr              error
	reactionUsersPeer        *model.Peer
	reactionUsersMsgID       int
	votePeer                 model.PeerKey
	voteMsgID                int
	voteOptions              [][]byte
	editedTitle              string
	editedAbout              string
	peerPhotoPath            string
	resolvedUsername         string
	resolvedMessage          int
	memberLoads              []model.PeerKey
	removedMember            model.PeerKey
	removedFrom              model.PeerKey
	joinLoads                []model.PeerKey
	resolvedJoinUser         model.PeerKey
	resolvedJoinOK           bool
	contactPhone             string
	contactFirst             string
	contactLast              string
	contactNote              string
	contactSaved             bool
	promotedPeer             model.PeerKey
	promotedMember           model.PeerKey
	promotedRights           model.AdminRights
	promotedRank             string
	demotedPeer              model.PeerKey
	demotedMember            model.PeerKey
	deletedContact           model.PeerKey
	archivedPeer             model.PeerKey
	archived                 bool
	unreadPeer               model.PeerKey
	unreadState              bool
	notifyPeer               model.PeerKey
	notifySettings           []model.NotifySettings
	locationPeer             model.PeerKey
	locationLat              float64
	locationLon              float64
	locationTitle            string
	locationAddress          string
	locationCaption          string
	locationReply            int
	locationTopic            int
	contactSendPeer          model.PeerKey
	contactSendContact       model.PeerKey
	contactSendCaption       string
	contactSendReply         int
	contactSendTopic         int
	pollPeer                 model.PeerKey
	pollDraft                model.PollDraft
	pollClosedPeer           model.PeerKey
	pollClosedID             int
	pollClosed               *model.Poll
	pollReply                int
	pollTopic                int
	todoPeer                 model.PeerKey
	todoDraft                model.TodoDraft
	todoReply                int
	todoTopic                int
	todoToggleMsg            int
	todoToggleIDs            []int
	todoToggleDone           bool
	folderLoads              []int
	deletedFolder            int
	renamedFolderID          int
	renamedTitle             string
	renamedEmoji             string
	createdFolderTitle       string
	createdFolderEmoji       string
	createdFolderPeers       []model.PeerKey
	folderOrder              []int
	folderColorID            int
	folderColor              int
	proxyMode                string
	connectionTests          int
	locked                   bool
	unlockErr                error
	unlockedPass             string
	passcodeEnabled          bool
	passcodeErr              error
	passcodeCurrent          string
	passcodeNext             string
	accounts                 []model.Account
	themes                   []model.CloudTheme
	themeLoads               int
	switchedAccount          int64
	addAccountCalls          int
	switchErr                error
	manualScheme             string
	manualHost               string
	manualPort               int
	manualUser               string
	manualPass               string
	manualErr                error
	pacSource                string
	pacErr                   error
	mtHost                   string
	mtPort                   int
	mtSecret                 string
	mtErr                    error
	download                 []byte
	streamOffset             int64
	downloadHold             bool
	exportMessages           []*model.Message
	exportPeers              []*model.Peer
	exportErr                error
	inlineResults            *model.InlineResults
	inlineErr                error
	inlineUser               string
	inlineText               string
	inlineSentQuery          int64
	inlineSentResult         string
	stickerSets              []model.StickerSet
	stickerSetDocs           map[int64][]model.Sticker
	stickerErr               error
	stickerSearchQuery       string
	stickerSearchResults     []model.Sticker
	stickerSearchErr         error
	stickerSearchNext        int
	stickerSearchMoreResults []model.Sticker
	stickerSearchPageOffsets []int
	sentSticker              model.Sticker
	savedGifs                []model.Sticker
	savedGifsErr             error
	sentGif                  model.Sticker
	removedGif               model.Sticker
	removeGifErr             error
	privacySettings          []model.PrivacySetting
	privacyErr               error
	privacySetKey            string
	privacySetValue          string
	privacyAllow             []model.PrivacyUser
	privacyDisallow          []model.PrivacyUser
	privacySetErr            error
	authorizations           []model.Authorization
	authErr                  error
	terminatedHash           int64
	terminateErr             error
	terminatedOthers         int
	terminateOthersErr       error
	twoStepState             model.TwoStepState
	twoStepStateErr          error
	twoStepCurrent           string
	twoStepNew               string
	twoStepHint              string
	twoStepUpdateErr         error
	peerPreview              *model.PeerPreview
	peerPreviewErr           error
	storyMsg                 *model.Message
	storyErr                 error
	payPeer                  model.PeerKey
	payMsgID                 int
	payErr                   error
	storyPeer                model.PeerKey
	storyID                  int
	joinedPeer               *model.Peer
	joinPeerErr              error
	invitePreview            *model.PeerPreview
	invitePreviewErr         error
	inviteHash               string
	invitedPeer              *model.Peer
	joinInviteErr            error
	exportedInvite           string
	exportInviteErr          error
	sharedMedia              []*model.Message
	sharedMediaDone          bool
	sharedMediaErr           error
	sharedMediaFilter        model.SearchFilter
	sharedMediaOffset        int
	inviteLinks              []model.ExportedInvite
	inviteListErr            error
	createdInvite            model.ExportedInvite
	inviteCreateErr          error
	inviteCreateTitle        string
	inviteCreateLimit        int
	inviteCreateExpire       time.Time
	inviteCreateRequest      bool
	inviteAllAdmins          bool
	editedInvite             model.ExportedInvite
	inviteEditErr            error
	inviteEditLink           string
	inviteEditTitle          string
	inviteEditLimit          int
	inviteEditRevoke         bool
	deletedInviteLink        string
	inviteDeleteErr          error
	uninstalledSet           model.StickerSet
	uninstallSetErr          error
	installedPack            string
	createdFolderFilters     model.FolderFilters
	installPackErr           error
	replacedMedia            *scheduledMediaReplacement
	translatedPeer           *model.Peer
	translatedMsgID          int
	translatedLang           string
	translation              string
	translationErr           error
}

type scheduledMediaReplacement struct {
	id      int
	path    string
	caption string
	date    time.Time
	repeat  int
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
