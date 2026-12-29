package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/secure"
	"github.com/alimy/graem/internal/store"
)

func (a *App) openStore(selfID int64) *store.Snapshot {
	a.storeOpenMu.Lock()
	defer a.storeOpenMu.Unlock()
	a.storeMu.Lock()
	if a.dataStore != nil && a.storeUser == selfID {
		a.storeMu.Unlock()
		return nil
	}
	old := a.dataStore
	a.dataStore = nil
	a.storeUser = 0
	a.storeMu.Unlock()
	if old != nil {
		_ = old.Close()
	}
	path := a.storePath(selfID)
	keyPath := filepath.Join(filepath.Dir(path), "cache.key")
	var master []byte
	if a.sessionStore != nil {
		master = a.sessionStore.MasterKey()
	}
	key, keyErr := secure.LoadOrCreateCacheKey(keyPath, master)
	if keyErr != nil {
		a.log.Zap.Warn("load cache key", zapErr(keyErr))
	}
	var dataStore *store.Store
	var err error
	if len(key) > 0 {
		dataStore, err = store.OpenEncrypted(path, key, func(err error) {
			a.log.Zap.Warn("message store", zapErr(err))
		})
	} else {
		dataStore, err = store.Open(path, func(err error) {
			a.log.Zap.Warn("message store", zapErr(err))
		})
	}
	if err != nil {
		a.log.Zap.Warn("open message store", zapErr(err))
		return nil
	}
	ctx, cancel := context.WithTimeout(a.ctx, 5*time.Second)
	snapshot, err := dataStore.LoadSnapshot(ctx)
	cancel()
	if err != nil {
		a.log.Zap.Warn("load message cache", zapErr(err))
	}
	a.storeMu.Lock()
	a.dataStore = dataStore
	a.storeUser = selfID
	a.storeMu.Unlock()
	if err != nil {
		return nil
	}
	return &snapshot
}

func (a *App) storePath(selfID int64) string {
	return filepath.Join(a.paths.DataDir, "accounts", strconv.FormatInt(selfID, 10), "cache.db")
}

func (a *App) saveAccount(self *model.Peer) {
	if self == nil {
		return
	}
	if err := writeAccount(a.paths.AccountFile, accountFromPeer(self)); err != nil {
		a.log.Zap.Warn("save account metadata", zapErr(err))
	}
}

func (a *App) loadCachedAccount() {
	if info, err := os.Stat(a.paths.SessionFile); err != nil || info.Size() == 0 {
		return
	}
	meta, err := readAccount(a.paths.AccountFile)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			a.log.Zap.Warn("read account metadata", zapErr(err))
		}
		return
	}
	if info, err := os.Stat(a.storePath(meta.UserID)); err != nil || info.Size() == 0 {
		return
	}
	go func() {
		snapshot := a.openStore(meta.UserID)
		if snapshot == nil {
			return
		}
		self := cachedSelf(snapshot.Peers, meta)
		if self == nil {
			return
		}
		a.post(func() {
			if a.ui == nil {
				return
			}
			a.cachePreview.Store(true)
			a.ui.OnCached(self, snapshot.Peers, snapshot.Dialogs)
			if len(snapshot.Folders) > 0 {
				a.ui.OnFolders(snapshot.Folders)
			}
			a.log.Zap.Info("showing cached account",
				zapInt64("user_id", meta.UserID),
				zapInt("dialogs", len(snapshot.Dialogs)),
			)
		})
	}()
}

func cachedSelf(peers []*model.Peer, meta accountMeta) *model.Peer {
	for _, p := range peers {
		if p != nil && (p.IsSelf || (p.Kind == model.PeerUser && p.ID == meta.UserID)) {
			return p
		}
	}
	if meta.UserID <= 0 {
		return nil
	}
	return &model.Peer{
		Key:      model.UserKey(meta.UserID),
		Kind:     model.PeerUser,
		ID:       meta.UserID,
		Title:    meta.Title,
		Username: meta.Username,
		IsSelf:   true,
	}
}

func (a *App) closeStore() {
	a.storeOpenMu.Lock()
	defer a.storeOpenMu.Unlock()
	a.storeMu.Lock()
	dataStore := a.dataStore
	a.dataStore = nil
	a.storeUser = 0
	a.storeMu.Unlock()
	if dataStore != nil {
		_ = dataStore.Close()
	}
}

func (a *App) currentStore() *store.Store {
	a.storeMu.Lock()
	defer a.storeMu.Unlock()
	return a.dataStore
}

func (a *App) PersistPeers(peers []*model.Peer) {
	if s := a.currentStore(); s != nil {
		s.SavePeers(peers)
	}
}

func (a *App) PersistContacts(peers []*model.Peer, replace bool) {
	if s := a.currentStore(); s != nil {
		s.SaveContacts(peers, replace)
	}
}

func (a *App) PersistFolders(folders []model.Folder) {
	if s := a.currentStore(); s != nil {
		s.SaveFolders(folders)
	}
}

func (a *App) PersistNote(peer model.PeerKey, note string) {
	if s := a.currentStore(); s != nil {
		s.SaveContactNote(peer, note)
	}
}

func (a *App) PersistTopics(peer model.PeerKey, topics []model.Topic) {
	if s := a.currentStore(); s != nil {
		s.SaveTopics(peer, topics)
	}
}

func (a *App) CachedTopics(peer model.PeerKey) ([]model.Topic, bool) {
	if s := a.currentStore(); s != nil {
		return s.LoadTopics(peer)
	}
	return nil, false
}

func (a *App) PersistDialogs(dialogs []*model.Dialog) {
	if s := a.currentStore(); s != nil {
		s.SaveDialogs(dialogs)
	}
}

func (a *App) PersistDialog(dialog *model.Dialog) {
	if s := a.currentStore(); s != nil {
		s.SaveDialog(dialog)
	}
}

func (a *App) PersistDraft(peer model.PeerKey, text string, entities []model.Entity, replyTo int) {
	if s := a.currentStore(); s != nil {
		s.SaveDraft(peer, text, entities, replyTo)
	}
}

func (a *App) PersistMessages(peer model.PeerKey, messages []*model.Message) {
	if s := a.currentStore(); s != nil {
		s.SaveMessages(peer, messages)
	}
}

func (a *App) PersistDeleteMessages(peer model.PeerKey, ids []int) {
	if s := a.currentStore(); s != nil {
		s.DeleteMessages(peer, ids)
	}
}

func (a *App) PersistClearHistory(peer model.PeerKey) {
	if s := a.currentStore(); s != nil {
		s.ClearHistory(peer)
	}
}

func (a *App) PersistDeleteChat(peer model.PeerKey) {
	if s := a.currentStore(); s != nil {
		s.DeleteChat(peer)
	}
}

func (a *App) PersistStickerSets(sets []model.StickerSet) {
	if s := a.currentStore(); s != nil {
		s.SaveStickerSets(sets)
	}
}

func (a *App) PersistStickerSet(set model.StickerSet, stickers []model.Sticker) {
	if s := a.currentStore(); s != nil {
		s.SaveStickerSet(set, stickers)
	}
}

func (a *App) CachedStickerSets() ([]model.StickerSet, bool) {
	if s := a.currentStore(); s != nil {
		return s.LoadStickerSets()
	}
	return nil, false
}

func (a *App) CachedStickerSet(setID int64) ([]model.Sticker, bool) {
	if s := a.currentStore(); s != nil {
		return s.LoadStickerSet(setID)
	}
	return nil, false
}

func (a *App) PersistCustomEmoji(docs []model.Sticker) {
	if s := a.currentStore(); s != nil {
		s.SaveCustomEmoji(docs)
	}
}

func (a *App) CachedCustomEmoji(ids []int64) ([]model.Sticker, bool) {
	if s := a.currentStore(); s != nil {
		return s.LoadCustomEmoji(ids)
	}
	return nil, false
}

func (a *App) DatabaseSize() int64 {
	if s := a.currentStore(); s != nil {
		return s.Size()
	}
	return 0
}

func (a *App) CompactDatabase() error {
	s := a.currentStore()
	if s == nil {
		return errors.New("message cache is not ready")
	}
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()
	return s.Compact(ctx)
}

func (a *App) CachedMessages(peer model.PeerKey, limit int) ([]*model.Message, bool) {
	s := a.currentStore()
	if s == nil {
		return nil, false
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	messages, err := s.LoadMessages(ctx, peer, limit)
	if err != nil {
		a.log.Zap.Warn("load cached messages", zapString("elapsed", time.Since(start).String()), zapErr(err))
		return nil, false
	}
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		a.log.Zap.Debug("load cached messages slow", zapString("elapsed", elapsed.String()), zapInt("messages", len(messages)))
	}
	return messages, true
}
