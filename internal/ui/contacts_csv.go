package appui

import (
	"bytes"
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/egoist/mygo"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

type contactCSV struct {
	First    string
	Last     string
	Phone    string
	Username string
}

func contactsToCSV(peers []*model.Peer) []byte {
	contacts := make([]*model.Peer, 0, len(peers))
	for _, peer := range peers {
		if peer != nil && peer.IsContact {
			contacts = append(contacts, peer)
		}
	}
	sort.SliceStable(contacts, func(i, j int) bool {
		return contacts[i].DisplayName() < contacts[j].DisplayName()
	})
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"first_name", "last_name", "phone", "username"})
	for _, contact := range contacts {
		_ = w.Write([]string{contact.FirstName, contact.LastName, contact.Phone, contact.Username})
	}
	w.Flush()
	return buf.Bytes()
}

func parseContactsCSV(r io.Reader) ([]contactCSV, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	out := make([]contactCSV, 0, len(rows))
	for i, row := range rows {
		if len(row) == 0 {
			continue
		}
		if i == 0 && strings.EqualFold(strings.TrimSpace(row[0]), "first_name") {
			continue
		}
		for len(row) < 4 {
			row = append(row, "")
		}
		first := strings.TrimSpace(row[0])
		last := strings.TrimSpace(row[1])
		phone := normalizePhone(row[2])
		if first == "" || !validPhone(phone) {
			continue
		}
		out = append(out, contactCSV{
			First:    first,
			Last:     last,
			Phone:    phone,
			Username: strings.TrimSpace(row[3]),
		})
	}
	return out, nil
}

func (a *App) exportContacts() {
	peers := make([]*model.Peer, 0, len(a.reg.Peers))
	count := 0
	for _, peer := range a.reg.Peers {
		peers = append(peers, peer)
		if peer != nil && peer.IsContact {
			count++
		}
	}
	if count == 0 {
		a.toast(i18n.T("contacts.none"))
		return
	}
	ctx := a.ctx
	go func() {
		data := contactsToCSV(peers)
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       i18n.T("settings.contacts.export"),
			DefaultPath: filepath.Join(a.paths.ConfigDir, "contacts.csv"),
			Filters: []mygo.FileFilter{{
				Name:       "CSV",
				Extensions: []string{"csv"},
				MIMETypes:  []string{"text/csv"},
			}},
		})
		if err != nil || path == "" {
			return
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			ctx.Post(func() { a.toast(i18n.T("contacts.exportFailed")) })
			return
		}
		ctx.Post(func() { a.toast(i18n.T("contacts.exported")) })
	}()
}

func (a *App) importContacts() {
	ctx := a.ctx
	go func() {
		path, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: i18n.T("settings.contacts.import"),
			Filters: []mygo.FileFilter{{
				Name:       "CSV",
				Extensions: []string{"csv"},
				MIMETypes:  []string{"text/csv", "text/plain"},
			}},
		})
		if err != nil || len(path) == 0 {
			return
		}
		file, err := os.Open(path[0])
		if err != nil {
			ctx.Post(func() { a.toast(i18n.T("contacts.importFailed")) })
			return
		}
		contacts, parseErr := parseContactsCSV(file)
		_ = file.Close()
		if parseErr != nil || len(contacts) == 0 {
			ctx.Post(func() { a.toast(i18n.T("contacts.importFailed")) })
			return
		}
		ctx.Post(func() {
			for _, contact := range contacts {
				a.service.AddContact(contact.Phone, contact.First, contact.Last)
			}
			a.toast(i18n.Tf("contacts.importing", len(contacts)))
		})
	}()
}
