package appui

import (
	"image"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
	"github.com/alimy/graem/internal/theme"
	"github.com/egoist/mygo/ui"
	xdraw "golang.org/x/image/draw"
)

func (a *App) OnAuth(state graemtg.AuthState) {
	a.starting.Set(false)
	if a.authForm != nil && a.auth.Peek().Step != state.Step {
		a.authForm.err.Set("")
	}
	if state.Step == graemtg.StepCode {
		a.codeResendLeft.Set(state.ResendIn)
	} else {
		a.codeResendLeft.Set(0)
	}
	a.auth.Set(state)
	if !a.ready.Get() {
		a.screen.Set(ScreenAuth)
	}
}

func (a *App) OnQRToken(token graemtg.QRToken) {
	a.qrError.Set("")
	if token.Image == nil {
		a.qrImage.Set(nil)
		a.qrError.Set(i18n.T("auth.qr.error"))
		return
	}
	img := token.Image
	side := int(theme.QRSize - 24)
	scaled := image.NewRGBA(image.Rect(0, 0, side, side))
	xdraw.NearestNeighbor.Scale(scaled, scaled.Bounds(), img, img.Bounds(), xdraw.Over, nil)
	bitmap := ui.NewBitmap(scaled).Pixelated()
	a.qrImage.Set(bitmap)
	a.qrExpires.Set(token.Expires)
}

func (a *App) OnCached(self *model.Peer, peers []*model.Peer, dialogs []*model.Dialog) {
	if a.ready.Peek() && a.connected.Peek() {
		return
	}
	if self != nil {
		self = a.reg.UpsertPeer(self)
		a.reg.Self = self
		a.savedDialog = nil
	}
	a.ready.Set(true)
	a.connected.Set(false)
	a.configured.Set(true)
	a.dialogsLoading.Set(true)
	a.screen.Set(ScreenMain)
	a.starting.Set(false)
	a.OnCache(peers, dialogs)
	a.dialogsLoading.Set(false)
	a.updateBadge()
}

func (a *App) OnReady(self *model.Peer) {
	wasOffline := !a.connected.Get()
	if self != nil {
		self = a.reg.UpsertPeer(self)
		a.reg.Self = self
		a.savedDialog = nil
	}
	a.ready.Set(true)
	a.connected.Set(true)
	a.service.LoadBlockedPeers()
	a.loadAvailableReactions()
	a.connectSlow.Set(false)
	a.configured.Set(true)
	if a.cfg.CloudThemeID != 0 && len(a.cfg.CloudVariants) == 0 {
		a.service.LoadThemes()
	}
	a.dialogsLoading.Set(true)
	a.screen.Set(ScreenMain)
	a.starting.Set(false)
	a.updateBadge()
	if wasOffline {
		a.resumeOfflineHistories()
	}
}

func (a *App) resumeOfflineHistories() {
	for _, h := range a.reg.Histories {
		if h != nil && !h.Primed && h.Loading {
			h.Loading = false
			h.Rebuild()
		}
	}
	key := model.PeerKey(a.selected.Peek())
	if key == "" {
		return
	}
	if h := a.reg.Histories[key]; h != nil && !h.Primed {
		a.openChat(key)
	}
}

func (a *App) OnLoggedOut() {
	a.starting.Set(false)
	a.gifSearchSeq++
	a.gifQuery.Set("")
	a.gifInline.Set(nil)
	a.gifSearching.Set(false)
	a.gifMoreLoading.Set(false)
	a.gifSearchErr.Set("")
	a.availableReactions = nil
	a.availableReactionsSet = false
	a.infoDialogOpen.Set(false)
	a.highlightPeer.Set("")
	a.highlightQuery.Set("")
	a.stickyDate.Set("")
	a.stopInlineAudio()
	a.closeGIFs()
	a.closeStickers()
	a.resetStickerSets()
	a.cacheStatsLoaded = false
	a.privacyValues = map[string]string{}
	a.privacyAllow = map[string][]model.PrivacyUser{}
	a.privacyDisallow = map[string][]model.PrivacyUser{}
	a.privacyLoaded = false
	a.privacyErr.Set("")
	a.privacyExceptions.open.Set(false)
	a.authorizations.Set(nil)
	a.authsLoaded = false
	a.authsErr.Set("")
	a.twoStepOpen.Set(false)
	a.twoStepEnabled.Set(false)
	a.twoStepHint.Set("")
	a.twoStepHintInput.Set("")
	a.twoStepCurrent.Set("")
	a.twoStepNew.Set("")
	a.twoStepErr.Set("")
	a.twoStepStateReady = false
	a.globalTTLLoaded = false
	a.globalTTL.Set(0)
	a.previewOpen.Set(false)
	a.previewTarget = nil
	a.preview.Set(nil)
	a.inviteLinkOpen.Set(false)
	a.inviteLinkPeer = nil
	a.inviteLinks.Set(nil)
	a.inviteFormOpen.Set(false)
	a.inviteEditing.Set("")
	a.inviteBusy.Set(false)
	a.openedKey = ""
	a.inviteAllAdmins.Set(false)
	a.inviteRequest.Set(false)
	a.sharedOpen.Set(false)
	a.sharedPeer = nil
	a.sharedItems.Set(nil)
	a.sharedGen++
	a.cropOpen.Set(false)
	a.cropImage = nil
	a.cropBitmap.Set(nil)
	a.cropInSettings.Set(false)
	a.cacheMediaFiles.Set(0)
	a.cacheMediaBytes.Set(0)
	a.cacheDBBytes.Set(0)
	a.customEmoji = map[int64]model.Sticker{}
	a.customEmojiLoading = map[int64]bool{}
	a.customEmojiFailed = map[int64]bool{}
	a.customEmojiSig = map[int64]*ui.Signal[int]{}
	a.customEmojiQueued = map[int64]bool{}
	a.customEmojiBatch = nil
	a.customEmojiBatchScheduled = false
	a.locked.Set(false)
	a.passcodeEnabled.Set(false)
	a.lockPass.Set("")
	a.reg.Peers = map[model.PeerKey]*model.Peer{}
	a.reg.Histories = map[model.PeerKey]*model.History{}
	a.reg.Dialogs = nil
	a.reg.Self = nil
	a.reg.Unread = 0
	a.reg.DialogsSig.Set(nil)
	a.reg.DialogsSig.Set([]*model.Dialog{})
	a.msgPeer = map[int]model.PeerKey{}
	a.drafts = map[model.PeerKey]string{}
	a.autoDownloads = map[string]bool{}
	a.mapPreviews = map[string]*ui.Signal[*ui.Bitmap]{}
	a.remoteImages = map[string]*ui.Signal[*ui.Bitmap]{}
	a.mapFailures = map[string]bool{}
	a.mapRev.Set(0)
	a.downloads.Set(nil)
	a.selected.Set("")
	a.archive.Set(false)
	a.folders.Set(nil)
	a.customFolder.Set(0)
	a.customDialogs.Set(nil)
	a.folderLoading.Set(0)
	a.draft.Set("")
	a.clearChatBack()
	a.replyTo.Set(nil)
	a.editing.Set(nil)
	a.settingsOpen.Set(false)
	a.setInfoOpen(false)
	a.narrowChat.Set(false)
	a.closePhotoViewer()
	a.viewerPhotos = nil
	a.viewerMsg.Set(nil)
	a.closeVideo()
	a.closeDownloads()
	a.cancelDownloads()
	a.closeFileArchive()
	a.fileArchive.Set(nil)
	a.closeAudio()
	a.closeReactionList()
	a.closeTranslation()
	a.searchOpen.Set(false)
	a.searchScope.Set("global")
	a.searchFilter.Set(model.SearchFilterAll)
	a.searchQuery.Set("")
	a.searchPeer = ""
	a.searchResults.Set(nil)
	a.searchLoading.Set(false)
	a.searchMoreLoading.Set(false)
	a.searchError.Set("")
	a.searchSeq++
	a.jumpID = 0
	a.jumpPeer = ""
	a.jumpContext.Set("")
	a.forwardOpen.Set(false)
	a.forwardQuery.Set("")
	a.forwardMsgs = nil
	a.forwardFrom = ""
	a.scheduleOpen.Set(false)
	a.scheduleText.Set("")
	a.scheduleErr.Set("")
	a.schedulePeer = ""
	a.scheduleReply = 0
	a.scheduleExistingID = 0
	a.scheduledOpen.Set(false)
	a.scheduledMsgs.Set(nil)
	a.scheduledLoading.Set(false)
	a.scheduledPeer = ""
	a.savedDialog = nil
	a.profileOpen.Set(false)
	a.profileFirst.Set("")
	a.profileChecking.Set(false)
	a.profileLast.Set("")
	a.profileBio.Set("")
	a.profileUsername.Set("")
	a.profileErr.Set("")
	a.groupEditOpen.Set(false)
	a.groupTitle.Set("")
	a.groupAbout.Set("")
	a.groupErr.Set("")
	a.groupPeer = ""
	a.membersOpen.Set(false)
	a.members.Set(nil)
	a.membersCount.Set(0)
	a.membersLoading.Set(false)
	a.membersQuery.Set("")
	a.membersPeer = ""
	a.joinOpen.Set(false)
	a.joinRequests.Set(nil)
	a.joinCount.Set(0)
	a.joinLoading.Set(false)
	a.joinPeer = ""
	a.folderEditOpen.Set(false)
	a.folderEditTitle.Set("")
	a.folderEditEmoji.Set("")
	a.folderEditErr.Set("")
	a.folderEditID = 0
	a.folderCreateOpen.Set(false)
	a.folderCreateTitle.Set("")
	a.folderCreateEmoji.Set("")
	a.folderCreateQuery.Set("")
	a.folderCreateSel.Set(nil)
	a.folderCreateErr.Set("")
	a.contactOpen.Set(false)
	a.contactPhone.Set("")
	a.contactFirst.Set("")
	a.contactLast.Set("")
	a.contactErr.Set("")
	a.contactPeer = ""
	a.contactEdit = false
	a.qrImage.Set(nil)
	a.ready.Set(false)
	a.connected.Set(true)
	a.auth.Set(graemtg.AuthState{Step: graemtg.StepWelcome})
	a.screen.Set(ScreenAuth)
	a.authForm.reset()
	a.updateBadge()
}
