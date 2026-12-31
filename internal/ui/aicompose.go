package appui

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) openAICompose() {
	if a.service == nil || !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	if strings.TrimSpace(a.draft.Peek()) == "" {
		a.toast(i18n.T("aiCompose.empty"))
		return
	}
	a.aiComposeErr.Set("")
	a.aiComposeBusy.Set(false)
	useStyle := false
	if peer := a.selectedPeer(); peer != nil {
		if d := a.reg.Dialog(peer.Key); d != nil && d.AIStyle != nil && !d.AIStyle.Empty() {
			useStyle = true
		}
	}
	a.aiComposeUseChatStyle.Set(useStyle)
	a.aiComposeOpen.Set(true)
	a.loadAIComposeTones()
}

func (a *App) closeAICompose() {
	if a.aiComposeBusy.Peek() {
		return
	}
	a.aiComposeOpen.Set(false)
}

func (a *App) loadAIComposeTones() {
	if a.service == nil || a.aiComposeTonesLoading.Peek() {
		return
	}
	a.aiComposeTonesLoading.Set(true)
	a.aiComposeTonesErr.Set("")
	go func() {
		tones, err := a.service.LoadAIComposeTones()
		a.postUI(func() {
			a.aiComposeTonesLoading.Set(false)
			if err != nil {
				a.aiComposeTonesErr.Set(err.Error())
				return
			}
			a.aiComposeTones.Set(tones)
		})
	}()
}

func (a *App) saveAIChatStyle(peerKey model.PeerKey, style model.AIComposeStyle) {
	if style.Empty() {
		return
	}
	peer := a.reg.Peer(peerKey)
	if peer == nil {
		return
	}
	copy := style
	if style.Tone != nil {
		tone := *style.Tone
		copy.Tone = &tone
	}
	if d := a.reg.Dialog(peerKey); d != nil {
		d.AIStyle = &copy
		d.Touch()
		a.saveDialog(d)
	}
	if a.service != nil {
		_ = a.service.SetAIChatStyle(peer, &copy)
	}
	a.toast(i18n.T("aiCompose.chatStyleSaved"))
}

func (a *App) applyAIComposeResult(peerKey model.PeerKey, result string, err error, style *model.AIComposeStyle) {
	a.aiComposeBusy.Set(false)
	if err != nil {
		a.aiComposeErr.Set(err.Error())
		return
	}
	if result == "" {
		a.aiComposeErr.Set(i18n.T("aiCompose.failed"))
		return
	}
	if a.composerArea != nil && a.composerArea.Valid() {
		a.composerArea.ReplaceText(0, len([]rune(a.draft.Peek())), result)
	}
	a.draft.Set(result)
	a.aiComposeOpen.Set(false)
	if style != nil {
		a.saveAIChatStyle(peerKey, *style)
	}
	a.toast(i18n.T("aiCompose.done"))
}

func (a *App) runAIComposeTone(tone model.AIComposeTone) {
	if a.aiComposeBusy.Peek() || a.service == nil {
		return
	}
	peer := a.selectedPeer()
	if peer == nil {
		return
	}
	text := a.draft.Peek()
	if strings.TrimSpace(text) == "" {
		a.aiComposeErr.Set(i18n.T("aiCompose.empty"))
		return
	}
	var style *model.AIComposeStyle
	if a.aiComposeUseChatStyle.Peek() {
		toneCopy := tone
		style = &model.AIComposeStyle{Tone: &toneCopy}
	}
	a.aiComposeBusy.Set(true)
	a.aiComposeErr.Set("")
	go func() {
		result, err := a.service.ComposeWithAITone(text, tone)
		a.postUI(func() { a.applyAIComposeResult(peer.Key, result, err, style) })
	}()
}

func (a *App) runAIComposeStyle(style model.AIComposeStyle) {
	if a.aiComposeBusy.Peek() || a.service == nil || style.Empty() {
		return
	}
	peer := a.selectedPeer()
	if peer == nil {
		return
	}
	text := a.draft.Peek()
	if strings.TrimSpace(text) == "" {
		a.aiComposeErr.Set(i18n.T("aiCompose.empty"))
		return
	}
	a.aiComposeBusy.Set(true)
	a.aiComposeErr.Set("")
	go func() {
		result, err := a.service.ComposeWithAIStyle(text, style)
		a.postUI(func() { a.applyAIComposeResult(peer.Key, result, err, nil) })
	}()
}

func (a *App) runAICompose(mode string) {
	if a.aiComposeBusy.Peek() || a.service == nil {
		return
	}
	text := a.draft.Peek()
	if strings.TrimSpace(text) == "" {
		a.aiComposeErr.Set(i18n.T("aiCompose.empty"))
		return
	}
	peer := a.selectedPeer()
	if peer == nil {
		return
	}
	proofread := mode == "proofread"
	emojify := mode == "emojify"
	translateTo := ""
	if mode == "translate" {
		translateTo = a.translateLang.Peek()
		if translateTo == "" {
			translateTo = a.translationLanguage()
		}
	}
	var style *model.AIComposeStyle
	if a.aiComposeUseChatStyle.Peek() {
		s := model.AIComposeStyle{Proofread: proofread, Emojify: emojify, TranslateTo: translateTo}
		if !s.Empty() {
			style = &s
		}
	}
	a.aiComposeBusy.Set(true)
	a.aiComposeErr.Set("")
	go func() {
		result, err := a.service.ComposeWithAI(text, proofread, emojify, translateTo)
		a.postUI(func() { a.applyAIComposeResult(peer.Key, result, err, style) })
	}()
}

func (a *App) aiComposeDialog() {
	ui.Dialog(a.aiComposeOpen, func(panel ui.Element) {
		panel.Label(i18n.T("aiCompose.title"))
		panel.Style(s.Width(440), s.MaxWidth(s.Percent(92)), s.Padding(20), s.Gap(12))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(i18n.T("aiCompose.title")).Style(
				s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Grow(1),
			)
			a.iconButton(iconClose, 32, a.closeAICompose)
		})
		ui.Text(i18n.T("aiCompose.hint")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Checkbox(a.aiComposeUseChatStyle, i18n.T("aiCompose.useChatStyle"))
		ui.Dynamic(func() {
			peer := a.selectedPeer()
			if peer == nil {
				return
			}
			d := a.reg.Dialog(peer.Key)
			if d == nil {
				return
			}
			d.Sig.Get()
			if d.AIStyle == nil || d.AIStyle.Empty() {
				return
			}
			style := *d.AIStyle
			ui.PrimaryButton(i18n.T("aiCompose.applyChatStyle")).Style(s.Width(s.Fill), s.Height(32)).
				Disabled(func() bool { return a.aiComposeBusy.Get() }).
				OnClick(func() { a.runAIComposeStyle(style) })
		})
		ui.Text(func() string {
			return model.FirstLine(a.draft.Get(), 200)
		}).Style(
			s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Padding(8, 10), s.Radius(8),
			s.Background(s.Palette.Surface), s.MaxLines(3),
		)
		ui.Show(func() bool { return a.aiComposeErr.Get() != "" }, func() {
			ui.Text(func() string { return a.aiComposeErr.Get() }).Style(
				s.FontSize(12), s.TextColor(s.Palette.Danger), s.MaxLines(2),
			)
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			for _, option := range []struct{ mode, label string }{
				{"proofread", i18n.T("aiCompose.proofread")},
				{"emojify", i18n.T("aiCompose.emojify")},
				{"translate", i18n.T("aiCompose.translate")},
			} {
				opt := option
				ui.Button(opt.label).Style(s.Grow(1), s.Height(34), s.FontSize(12)).
					Disabled(func() bool { return a.aiComposeBusy.Get() }).
					OnClick(func() { a.runAICompose(opt.mode) })
			}
		})
		ui.Dynamic(func() {
			a.aiComposeTonesLoading.Get()
			a.aiComposeTones.Get()
			if a.aiComposeTonesLoading.Peek() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Spinner().Style(s.Width(14), s.Height(14))
					ui.Text(i18n.T("chats.loading")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			tones := a.aiComposeTones.Get()
			if len(tones) == 0 {
				return
			}
			ui.Text(i18n.T("aiCompose.tones")).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
			for i := 0; i < len(tones); i += 2 {
				end := i + 2
				if end > len(tones) {
					end = len(tones)
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					for _, tone := range tones[i:end] {
						tone := tone
						ui.Button(tone.Title).Style(s.Grow(1), s.Height(32), s.FontSize(12)).
							Disabled(func() bool { return a.aiComposeBusy.Get() }).
							OnClick(func() { a.runAIComposeTone(tone) })
					}
				})
			}
		})
		ui.Show(func() bool { return a.aiComposeBusy.Get() }, func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Spinner().Style(s.Width(14), s.Height(14))
				ui.Text(i18n.T("aiCompose.busy")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}
