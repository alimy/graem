package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/alimy/graem/internal/model"
)

type accountMeta struct {
	UserID   int64  `json:"user_id"`
	Title    string `json:"title,omitempty"`
	Username string `json:"username,omitempty"`
}

func readAccount(path string) (accountMeta, error) {
	var meta accountMeta
	data, err := os.ReadFile(path)
	if err != nil {
		return meta, err
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return meta, fmt.Errorf("parse account metadata: %w", err)
	}
	if meta.UserID <= 0 {
		return meta, errors.New("account metadata has no user id")
	}
	return meta, nil
}

func writeAccount(path string, meta accountMeta) error {
	if meta.UserID <= 0 {
		return errors.New("account metadata has no user id")
	}
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func accountFromPeer(self *model.Peer) accountMeta {
	if self == nil {
		return accountMeta{}
	}
	return accountMeta{UserID: self.ID, Title: self.Title, Username: self.Username}
}
