package appui

import (
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	graemtg "github.com/alimy/graem/internal/tg"
	"github.com/alimy/graem/internal/theme"
)

type authForm struct {
	phone    *ui.Signal[string]
	code     *ui.Signal[string]
	password *ui.Signal[string]
	first    *ui.Signal[string]
	last     *ui.Signal[string]
	err      *ui.Signal[string]
}

func newAuthForm() *authForm {
	return &authForm{
		phone:    ui.NewSignal("+"),
		code:     ui.NewSignal(""),
		password: ui.NewSignal(""),
		first:    ui.NewSignal(""),
		last:     ui.NewSignal(""),
		err:      ui.NewSignal(""),
	}
}

func (f *authForm) reset() {
	f.phone.Set("+")
	f.code.Set("")
	f.password.Set("")
	f.first.Set("")
	f.last.Set("")
	f.err.Set("")
}

var (
	authPage = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center),
		ui.GradientFill(ui.LinearGradient{
			From:  theme.LD("#e0e8df", "#0e1621"),
			To:    theme.LD("#b6cbbf", "#1b2733"),
			Angle: 135,
		}),
	)
	authCard = s.Of(
		s.Width(theme.AuthColumnWidth+56),
		s.Padding(32, 28),
		s.Gap(12),
		s.Radius(16),
		s.Align(s.Center),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Spread: -6, Color: s.RGBA(0, 0, 0, 0.16)}),
	)
	authTitle          = s.Of(s.FontSize(20), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.TextAlign(s.Center))
	authHint           = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center), s.LineHeight(1.4))
	authError          = s.Of(s.FontSize(13), s.TextColor(s.Palette.Danger), s.TextAlign(s.Center))
	authInput          = s.Of(s.Width(theme.AuthFieldWidth), s.Height(theme.AuthFieldHeight), s.PaddingX(12), s.FontSize(16), s.Radius(8))
	authButton         = s.Of(s.Width(theme.AuthButtonWidth), s.Height(theme.AuthButtonHeight), s.FontSize(15), s.FontWeight(s.Semibold))
	authLink           = s.Of(s.FontSize(13), s.TextColor(s.Palette.Accent), s.Cursor(s.CursorPointer), s.Hover(s.Underline(true)))
	authSpacer         = s.Of(s.Height(6))
	authDivider        = s.Of(s.Width(theme.AuthButtonWidth), s.Height(1), s.Background(s.Palette.Border))
	savedAccountButton = s.Of(
		s.Width(theme.AuthButtonWidth), s.MinHeight(52), s.Padding(7, 10), s.Radius(10),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	qrBox = s.Of(s.Padding(12), s.Radius(12), s.Background(s.RGB(255, 255, 255)))
)

func (a *App) startupView() {
	ui.Box().Style(authPage).Children(func() {
		ui.Column().Style(authCard).Children(func() {
			a.brand()
			ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Padding(12)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("auth.connecting")).Style(authHint)
			})
		})
	})
}

func (a *App) authView() {
	ui.Box().Style(authPage).Children(func() {
		ui.Column().Style(authCard).Children(func() {
			a.brand()
			ui.DynamicOn(func() graemtg.AuthStep { return a.auth.Get().Step }, func(step graemtg.AuthStep) {
				switch step {
				case graemtg.StepWelcome:
					a.authWelcome()
				case graemtg.StepQR:
					a.authQR()
				case graemtg.StepPhone:
					a.authPhone()
				case graemtg.StepCode:
					a.authCode()
				case graemtg.StepPassword:
					a.authPassword()
				case graemtg.StepSignUp:
					a.authSignUp()
				default:
					ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
						ui.Spinner()
						ui.Text(i18n.T("auth.connecting")).Style(authHint)
					})
				}
			})
			a.authErrorLine()
		})
	})
}

func (a *App) brand() {
	ui.Column().Style(s.Align(s.Center), s.Gap(2), s.PaddingBottom(8)).Children(func() {
		ui.Text("Græm").Style(s.FontSize(34), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.TextAlign(s.Center))
		ui.Text("Telegram Desktop in Go").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
	})
}

func (a *App) authWelcome() {
	ui.Text(i18n.T("auth.welcome.title")).Style(authTitle)
	ui.Text(i18n.T("auth.welcome.subtitle")).Style(authHint)
	ui.Box().Style(authSpacer)
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
		ui.PrimaryButton(i18n.T("auth.start")).Style(authButton).OnClick(func() {
			a.service.StartQR()
		})
	})
	ui.Row().Style(s.Justify(s.Center)).Children(func() {
		ui.Text(i18n.T("auth.qr.phone")).Style(authLink).OnClick(func() {
			a.service.UsePhone()
		})
	})
	ui.Show(func() bool { return len(a.accounts.Get()) > 0 }, a.savedAccounts)
}

func (a *App) authQR() {
	ui.Text(i18n.T("auth.qr.title")).Style(authTitle)
	ui.Text(i18n.T("auth.qr.hint")).Style(authHint)
	ui.Row().Style(s.Justify(s.Center), s.PaddingY(6)).Children(func() {
		ui.Box().Style(qrBox).Children(func() {
			ui.Dynamic(func() {
				if bitmap := a.qrImage.Get(); bitmap != nil {
					ui.Image(bitmap).Fit(ui.FillBox).Style(s.Width(156), s.Height(156)).Label("QR code")
				} else {
					ui.Column().Style(s.Width(156), s.Height(156), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Spinner()
						ui.Text(i18n.T("auth.qr.generating")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.PaddingTop(8))
					})
				}
			})
		})
	})
	ui.Show(func() bool { return a.qrError.Get() != "" }, func() {
		ui.Text(func() string { return a.qrError.Get() }).Style(authError)
	})
	ui.Text(func() string {
		if a.qrImage.Get() == nil {
			return ""
		}
		if left := a.qrRemaining(); left > 0 {
			return i18n.Tf("auth.qr.expiresIn", left)
		}
		return i18n.T("auth.qr.expired")
	}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
	ui.Row().Style(s.Justify(s.Center), s.Gap(14)).Children(func() {
		ui.Text(i18n.T("auth.qr.phone")).Style(authLink).OnClick(func() {
			a.service.UsePhone()
		})
		ui.Text(i18n.T("auth.qr.refresh")).Style(authLink).OnClick(a.refreshQR)
	})
}

func (a *App) refreshQR() {
	a.qrImage.Set(nil)
	a.qrError.Set("")
	a.qrExpires.Set(time.Time{})
	a.service.StartQR()
}

func (a *App) qrRemaining() int {
	a.tick.Get()
	expires := a.qrExpires.Get()
	if expires.IsZero() {
		return 0
	}
	left := time.Until(expires)
	if left <= 0 {
		return 0
	}
	seconds := int(left / time.Second)
	if left%time.Second != 0 {
		seconds++
	}
	return seconds
}

func (a *App) authPhone() {
	ui.Text(i18n.T("auth.phone.title")).Style(authTitle)
	ui.Text(i18n.T("auth.phone.hint")).Style(authHint)
	ui.Row().Style(s.Justify(s.Center)).Children(func() {
		a.phoneInput().OnSubmit(func() { a.submitPhone() }).Style(authInput)
	})
	ui.Row().Style(s.Justify(s.Center), s.Gap(8)).Children(func() {
		ui.PrimaryButton(i18n.T("auth.next")).Style(authButton).OnClick(func() {
			a.submitPhone()
		})
	})
	ui.Row().Style(s.Justify(s.Center)).Children(func() {
		ui.Text(i18n.T("auth.code.qr")).Style(authLink).OnClick(func() {
			a.service.StartQR()
		})
	})
}

func (a *App) phoneInput() *ui.TextInputElement {
	return ui.TextInput(a.authForm.phone).
		Placeholder("+1 555 0100").
		MaxLength(24)
}

func (a *App) submitPhone() {
	phone := normalizePhone(a.authForm.phone.Peek())
	if !validPhone(phone) {
		a.authForm.err.Set(i18n.T("auth.phone.invalid"))
		return
	}
	a.authForm.phone.Set(phone)
	a.authForm.err.Set("")
	a.service.SendCode(phone)
}

func (a *App) authCode() {
	ui.Text(i18n.T("auth.code.title")).Style(authTitle)
	ui.Text(func() string {
		state := a.auth.Get()
		switch state.CodeType {
		case "email":
			if state.EmailPattern != "" {
				return i18n.Tf("auth.code.emailHint", state.EmailPattern)
			}
			return i18n.T("auth.code.emailGeneric")
		case "app":
			return i18n.T("auth.code.appHint")
		case "call":
			return i18n.T("auth.code.callHint")
		case "flashcall":
			return i18n.T("auth.code.flashHint")
		case "fragment":
			return i18n.T("auth.code.fragmentHint")
		case "emailrequired":
			return i18n.T("auth.code.emailRequired")
		default:
			phone := state.Phone
			if phone == "" {
				phone = a.authForm.phone.Peek()
			}
			return i18n.T("auth.code.hint") + " " + maskPhone(phone)
		}
	}).Style(authHint)
	ui.Row().Style(s.Justify(s.Center)).Children(func() {
		ui.TextInput(a.authForm.code).
			Placeholder(i18n.T("auth.code.placeholder")).
			MaxLength(10).
			OnSubmit(func() { a.submitCode() }).
			Style(s.Of(authInput, s.Height(50), s.FontSize(22), s.TextAlign(s.Center), s.LetterSpacing(8)))
	})
	ui.Row().Style(s.Justify(s.Center)).Children(func() {
		ui.PrimaryButton(i18n.T("auth.next")).Style(authButton).OnClick(func() { a.submitCode() })
	})
	ui.Row().Style(s.Justify(s.Center)).Children(func() {
		ui.Show(func() bool { return a.codeResendRemaining() > 0 }, func() {
			ui.Text(func() string {
				return i18n.Tf("auth.code.resendIn", a.codeResendRemaining())
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		}, func() {
			ui.Text(i18n.T("auth.code.resend")).Style(authLink).OnClick(a.resendCode)
		})
	})
	ui.Row().Style(s.Justify(s.Center)).Children(func() {
		ui.Text(i18n.T("auth.code.qr")).Style(authLink).OnClick(func() {
			a.service.StartQR()
		})
	})
}

func (a *App) codeResendRemaining() int {
	return a.codeResendLeft.Get()
}

func (a *App) resendCode() {
	a.authForm.err.Set("")
	a.codeResendLeft.Set(30)
	a.service.ResendCode()
}

func (a *App) submitCode() {
	code := strings.TrimSpace(a.authForm.code.Peek())
	if code == "" {
		a.authForm.err.Set(i18n.T("auth.code.invalid"))
		return
	}
	a.authForm.err.Set("")
	a.service.SubmitCode(code)
}

func (a *App) authPassword() {
	ui.Text(i18n.T("auth.password.title")).Style(authTitle)
	ui.Text(i18n.T("auth.password.hint")).Style(authHint)
	ui.Row().Style(s.Justify(s.Center)).Children(func() {
		ui.TextInput(a.authForm.password).
			Placeholder(i18n.T("auth.password.placeholder")).
			Password(true).
			OnSubmit(func() { a.submitPassword() }).
			Style(authInput)
	})
	ui.Row().Style(s.Justify(s.Center)).Children(func() {
		ui.PrimaryButton(i18n.T("auth.next")).Style(authButton).OnClick(func() { a.submitPassword() })
	})
	ui.Row().Style(s.Justify(s.Center)).Children(func() {
		ui.Text(i18n.T("auth.code.qr")).Style(authLink).OnClick(func() {
			a.service.StartQR()
		})
	})
}

func (a *App) submitPassword() {
	password := a.authForm.password.Peek()
	if password == "" {
		a.authForm.err.Set(i18n.T("auth.password.invalid"))
		return
	}
	a.authForm.err.Set("")
	a.service.SubmitPassword(password)
}

func (a *App) authSignUp() {
	ui.Text(i18n.T("auth.signup.title")).Style(authTitle)
	ui.Text(i18n.T("auth.signup.hint")).Style(authHint)
	ui.Row().Style(s.Justify(s.Center)).Children(func() {
		ui.TextInput(a.authForm.first).
			Placeholder(i18n.T("auth.signup.first")).
			OnSubmit(func() { a.submitSignUp() }).
			Style(authInput)
	})
	ui.Row().Style(s.Justify(s.Center)).Children(func() {
		ui.TextInput(a.authForm.last).
			Placeholder(i18n.T("auth.signup.last")).
			OnSubmit(func() { a.submitSignUp() }).
			Style(authInput)
	})
	ui.Row().Style(s.Justify(s.Center)).Children(func() {
		ui.PrimaryButton(i18n.T("auth.next")).Style(authButton).OnClick(func() { a.submitSignUp() })
	})
	ui.Text(i18n.T("auth.signup.terms")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
}

func (a *App) submitSignUp() {
	first := strings.TrimSpace(a.authForm.first.Peek())
	last := strings.TrimSpace(a.authForm.last.Peek())
	if first == "" {
		a.authForm.err.Set(i18n.T("auth.signup.required"))
		return
	}
	a.authForm.err.Set("")
	a.service.SubmitSignUp(first, last)
}

func (a *App) authErrorLine() {
	ui.Show(func() bool {
		return a.authForm.err.Get() != "" || a.auth.Get().Error != ""
	}, func() {
		ui.Text(func() string {
			if e := a.authForm.err.Get(); e != "" {
				return e
			}
			return a.auth.Get().Error
		}).Style(authError)
	})
}

func (a *App) configView() {
	ui.Box().Style(authPage).Children(func() {
		ui.Column().Style(s.Of(authCard, s.Width(s.Percent(94)), s.MaxWidth(560), s.Gap(14))).Children(func() {
			ui.Text("Græm").Style(s.FontSize(34), s.FontWeight(s.Semibold), s.TextAlign(s.Center))
			ui.Text(i18n.T("config.title")).Style(authTitle)
			ui.Text(i18n.T("config.hint")).Style(authHint)
			ui.Text(i18n.T("config.needed")).Style(s.Of(authHint, s.FontSize(12)))
			ui.Text(i18n.T("config.path")).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
			ui.Text(a.paths.ConfigFile).Selectable().Style(s.FontSize(12), s.Font("monospace"), s.Background(s.Palette.Surface), s.Padding(8), s.Radius(6))
			ui.Row().Style(s.Justify(s.Center), s.Gap(10), s.PaddingTop(8)).Children(func() {
				ui.PrimaryButton(i18n.T("config.retry")).Style(s.Width(160), s.Height(38)).OnClick(func() {
					a.retryConfig()
				})
				ui.Button(i18n.T("config.quit")).Style(s.Width(120), s.Height(38)).OnClick(func() {
					mygo.App.Quit()
				})
			})
		})
	})
}

func normalizePhone(phone string) string {
	phone = strings.TrimSpace(phone)
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	phone = strings.ReplaceAll(phone, "(", "")
	phone = strings.ReplaceAll(phone, ")", "")
	if phone != "" && !strings.HasPrefix(phone, "+") {
		phone = "+" + phone
	}
	return phone
}

func validPhone(phone string) bool {
	if !strings.HasPrefix(phone, "+") {
		return false
	}
	digits := 0
	for _, r := range phone[1:] {
		if r < '0' || r > '9' {
			return false
		}
		digits++
	}
	return digits >= 7 && digits <= 15
}

func maskPhone(phone string) string {
	if len(phone) <= 4 {
		return phone
	}
	return strings.Repeat("•", len(phone)-4) + phone[len(phone)-4:]
}
