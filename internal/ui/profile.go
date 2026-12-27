package appui

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
)

var (
	profileField = s.Of(
		s.Width(s.Fill), s.Height(36), s.PaddingX(10), s.FontSize(13), s.Radius(6),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	profileLabel = s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
	profileError = s.Of(s.FontSize(12), s.TextColor(s.Palette.Danger))
)

func (a *App) openProfileEditor() {
	self := a.reg.Self
	if self == nil {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.profileFirst.Set(self.FirstName)
	a.profileLast.Set(self.LastName)
	a.profileBio.Set(self.Bio)
	a.profileUsername.Set(self.Username)
	a.profileErr.Set("")
	a.profileChecking.Set(false)
	a.profileGen++
	a.profileOpen.Set(true)
	if a.ctx != nil {
		a.ctx.After(50*time.Millisecond, func() {
			if a.profileEl.Valid() {
				a.profileEl.Focus()
			}
		})
	}
}

func (a *App) closeProfileEditor() {
	a.profileOpen.Set(false)
	a.profileChecking.Set(false)
	a.profileGen++
}

func (a *App) commitProfile(first, username string) {
	a.service.UpdateProfile(first, a.profileLast.Peek(), a.profileBio.Peek())
	current := ""
	if self := a.reg.Self; self != nil {
		current = self.Username
	}
	if username != current {
		a.service.UpdateUsername(username)
	}
	a.profileOpen.Set(false)
	a.profileGen++
}

func (a *App) changeProfilePhoto() {
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	ctx := a.ctx
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title: i18n.T("profile.changePhoto"),
			Filters: []mygo.FileFilter{{
				Name:       "Images",
				Extensions: []string{"jpg", "jpeg", "png", "webp"},
				MIMETypes:  []string{"image/*"},
			}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		ctx.Post(func() { a.openCropEditor(paths[0], "", true) })
	}()
}

func (a *App) uploadProfilePhoto(path string) {
	if path == "" {
		return
	}
	a.service.UploadProfilePhoto(path)
	a.toast(i18n.T("profile.uploading"))
}

func (a *App) saveProfile() {
	first := strings.TrimSpace(a.profileFirst.Peek())
	if first == "" {
		a.profileErr.Set(i18n.T("profile.required"))
		return
	}
	username := strings.TrimPrefix(strings.TrimSpace(a.profileUsername.Peek()), "@")
	if username != "" && !validUsername(username) {
		a.profileErr.Set(i18n.T("profile.invalidUsername"))
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	current := ""
	if self := a.reg.Self; self != nil {
		current = self.Username
	}
	if username == "" || username == current {
		a.commitProfile(first, username)
		return
	}
	a.profileChecking.Set(true)
	a.profileErr.Set("")
	a.profileGen++
	gen := a.profileGen
	go func() {
		available, err := a.service.CheckUsername(username)
		a.postUI(func() {
			if gen != a.profileGen || !a.profileOpen.Peek() {
				return
			}
			a.profileChecking.Set(false)
			if err != nil {
				a.profileErr.Set(i18n.T("profile.usernameFailed"))
				return
			}
			if !available {
				a.profileErr.Set(i18n.T("profile.usernameTaken"))
				return
			}
			a.commitProfile(first, username)
		})
	}()
}

func validUsername(username string) bool {
	if len(username) < 5 || len(username) > 32 {
		return false
	}
	for i, r := range username {
		switch {
		case i == 0 && ((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')):
		case i > 0 && ((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_'):
		default:
			return false
		}
	}
	return true
}

func (a *App) profileDialog() {
	ui.Dialog(a.profileOpen, func(panel ui.Element) {
		panel.Label(i18n.T("profile.title"))
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(520), s.Padding(20), s.Gap(10))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("profile.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeProfileEditor)
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(14), s.PaddingBottom(4)).Children(func() {
			ui.Dynamic(func() {
				if self := a.reg.Self; self != nil {
					self.Sig.Get()
					a.avatarView(self, 64)
				}
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(func() string {
					if self := a.reg.Self; self != nil {
						self.Sig.Get()
						return self.DisplayName()
					}
					return ""
				}).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.SingleLine(true))
				ui.Text(func() string {
					if self := a.reg.Self; self != nil && self.Username != "" {
						return "@" + self.Username
					}
					return ""
				}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
			ui.Button(i18n.T("profile.changePhoto")).OnClick(a.changeProfilePhoto)
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("profile.first")).Style(profileLabel)
				ui.TextInput(a.profileFirst).
					Placeholder(i18n.T("profile.first")).
					MaxLength(64).
					Style(profileField).
					Label(i18n.T("profile.first")).
					Ref(&a.profileEl)
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(i18n.T("profile.last")).Style(profileLabel)
				ui.TextInput(a.profileLast).
					Placeholder(i18n.T("profile.last")).
					MaxLength(64).
					Style(profileField).
					Label(i18n.T("profile.last"))
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("profile.username")).Style(profileLabel)
			ui.TextInput(a.profileUsername).
				Placeholder(i18n.T("profile.username")).
				MaxLength(32).
				Style(profileField).
				Label(i18n.T("profile.username"))
		})
		ui.Show(func() bool { return a.profileChecking.Get() }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("profile.usernameChecking")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Text(i18n.T("profile.bio")).Style(profileLabel)
			ui.TextInput(a.profileBio).
				Placeholder(i18n.T("profile.bio")).
				MaxLength(70).
				Style(profileField).
				Label(i18n.T("profile.bio"))
		})
		ui.Show(func() bool { return a.profileErr.Get() != "" }, func() {
			ui.Text(func() string { return a.profileErr.Get() }).Style(profileError)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.PaddingTop(4)).Children(func() {
			ui.Button(i18n.T("common.cancel")).OnClick(a.closeProfileEditor)
			ui.PrimaryButton(i18n.T("common.save")).
				Disabled(func() bool {
					return strings.TrimSpace(a.profileFirst.Get()) == "" || a.profileChecking.Get()
				}).
				OnClick(a.saveProfile)
		})
	})
}
