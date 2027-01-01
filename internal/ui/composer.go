package appui

import (
	"strings"
	"time"

	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	"github.com/alimy/graem/internal/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) composerView(key model.PeerKey, peer *model.Peer) {
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.DynamicOn(func() string {
			peer.Sig.Get()
			return a.composerAction(peer)
		}, func(action string) {
			if action == "" {
				a.composerInputView(key, peer)
				return
			}
			a.composerActionBar(key, peer, action)
		})
	})
}

func (a *App) composerFormatBarView() {
	ui.Row().Style(composerFormatBar).Children(func() {
		formats := []struct {
			label   string
			tooltip string
			action  func()
		}{
			{"B", i18n.T("chat.formatBold"), a.boldSelection},
			{"I", i18n.T("chat.formatItalic"), a.italicSelection},
			{"U", i18n.T("chat.formatUnderline"), a.underlineSelection},
			{"S", i18n.T("chat.formatStrike"), a.strikeSelection},
			{"||", i18n.T("chat.formatSpoiler"), a.spoilerSelection},
			{"</>", i18n.T("chat.formatCode"), a.codeSelection},
			{"Link", i18n.T("chat.formatLink"), a.linkSelection},
		}
		for _, format := range formats {
			format := format
			weight := s.Semibold
			ui.Box().Style(composerFormatButton).
				Label(format.tooltip).Tooltip(format.tooltip).
				Focusable().Role(ui.RoleButton).Children(func() {
				ui.Text(format.label).Style(
					s.FontSize(12), s.FontWeight(weight), s.TextColor(s.Palette.TextMuted),
				)
			}).OnClick(format.action)
		}
	})
}

func (a *App) composerInputView(key model.PeerKey, peer *model.Peer) {
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Show(func() bool {
			return a.replyTo.Get() != nil || a.editing.Get() != nil || a.silent.Get() || a.effectID.Get() != 0
		}, func() {
			a.composerModeBar()
		})
		ui.Show(func() bool {
			peer.Sig.Get()
			return peer.SlowModeSeconds > 0
		}, func() {
			ui.Row().Style(s.Padding(4, 12), s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Icon(iconClock).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted))
				ui.Text(func() string {
					peer.Sig.Get()
					return i18n.Tf("chat.slowModeHint", model.DurationLabel(peer.SlowModeSeconds))
				}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.DynamicOn(func() bool {
			return strings.TrimSpace(a.draft.Get()) != "" || a.editing.Get() != nil
		}, func(show bool) {
			if show {
				a.composerFormatBarView()
			}
		})
		ui.Show(func() bool { return a.uploading.Get() }, func() {
			ui.Row().Style(s.Padding(2, 14), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Spinner()
				ui.Text(i18n.T("chat.uploading")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Row().Style(composerBar).Children(func() {
			ui.Show(func() bool {
				peer.Sig.Get()
				return peer.CanSendMedia()
			}, func() {
				attach := a.iconButtonElement(iconAttach, 40, func() {
					a.attachOpen.Update(func(open bool) bool { return !open })
				})
				attach.Label(i18n.T("chat.attach"))
				attach.Style(s.Background(func() s.Color {
					if a.attachOpen.Get() {
						return s.Palette.SurfaceHover
					}
					return s.Transparent
				}))
				attach.OnHover(a.hoverAttach)
				ui.Popover(attach, a.attachOpen, func(panel ui.Element) {
					panel.OnHover(a.hoverAttachPanel)
					a.attachPanel(panel)
				})
			})
			ui.Show(func() bool {
				peer.Sig.Get()
				return peer.CanSendText()
			}, func() {
				area := ui.TextArea(a.draft).
					Placeholder(i18n.T("chat.placeholder")).
					Lines(1, 8).
					OnChange(func() {
						a.service.SetTyping(peer, a.topicIDFor(peer))
						text := a.draft.Peek()
						a.drafts[key] = text
						if d := a.reg.Dialog(key); d != nil {
							d.Draft = text
							d.Touch()
						}
						if a.hooks.Store != nil {
							reply := 0
							if m := a.replyTo.Peek(); m != nil {
								reply = m.ID
							}
							a.hooks.Store.PersistDraft(key, text, nil, reply)
						}
						a.inlineQueryChanged(text)
						a.commandQueryChanged(text)
						a.emojiSuggestChanged(text)
						if !a.emojiSuggestOpen.Peek() {
							a.maybeAutoReplaceEmoji()
						}
					}).
					OnSubmit(a.send)
				area.Label(i18n.T("chat.messageField"))
				area.OnTextKey(func(ev ui.TextKey) bool {
					if ev.Key == ui.KeyTab && a.commandOpen.Peek() {
						if a.applySelectedBotCommand() {
							return true
						}
					}
					if ev.Key == ui.KeyTab && a.emojiSuggestOpen.Peek() {
						if a.applyFirstEmojiSuggestion() {
							return true
						}
					}
					if a.commandOpen.Peek() && ev.Key == ui.KeyDown && ev.Mods == 0 {
						return a.moveCommandSelection(1)
					}
					if a.commandOpen.Peek() && ev.Key == ui.KeyUp && ev.Mods == 0 {
						return a.moveCommandSelection(-1)
					}
					if ev.Key == ui.KeyEscape && a.emojiSuggestOpen.Peek() {
						a.closeEmojiSuggest()
						return true
					}
					if ev.Mods&ui.Cmd != 0 {
						shift := ev.Mods&ui.Shift != 0
						switch {
						case !shift && ev.Key == ui.KeyB:
							a.boldSelection()
							return true
						case !shift && ev.Key == ui.KeyI:
							a.italicSelection()
							return true
						case !shift && ev.Key == ui.KeyU:
							a.underlineSelection()
							return true
						case !shift && ev.Key == ui.KeyK:
							a.linkSelection()
							return true
						case shift && ev.Key == ui.KeyS:
							a.strikeSelection()
							return true
						case shift && ev.Key == ui.KeyP:
							a.spoilerSelection()
							return true
						case shift && ev.Key == ui.KeyM:
							a.codeSelection()
							return true
						}
					}
					if ev.Key == ui.KeyUp && ev.Mods == 0 && strings.TrimSpace(a.draft.Peek()) == "" &&
						a.editing.Peek() == nil && a.replyTo.Peek() == nil {
						if last := a.lastEditableOutgoing(); last != nil {
							a.editMessage(last)
							return true
						}
					}
					if ev.Key == ui.KeyEscape && a.commandOpen.Peek() {
						a.closeCommands()
						return true
					}
					if ev.Key == ui.KeyEscape && a.inlineOpen.Peek() {
						a.closeInline()
						return true
					}
					if ev.Key == ui.KeyEscape && (a.replyTo.Peek() != nil || a.editing.Peek() != nil) {
						a.cancelComposerMode()
						return true
					}
					if ev.Key == ui.KeyEnter && ev.Mods&ui.Shift == 0 {
						if a.sendOnEnter.Get() {
							a.send()
							return true
						}
					}
					return false
				})
				a.composerArea = area
				area.Style(composerField)
				area.Ref(&a.composer)
				ui.Popover(area.Element, a.inlineOpen, func(panel ui.Element) {
					a.inlinePanel(panel)
				}, ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: 6})
				ui.Popover(area.Element, a.commandOpen, func(panel ui.Element) {
					a.commandPanel(panel)
				}, ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: 6})
				ui.Popover(area.Element, a.emojiSuggestOpen, func(panel ui.Element) {
					a.emojiSuggestPanel(panel)
				}, ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: 6})
				emoji := a.iconButtonElement(iconEmoji, 40, func() {
					a.emojiOpen.Update(func(open bool) bool { return !open })
				})
				emoji.Label(i18n.T("chat.emoji"))
				emoji.Style(s.Background(func() s.Color {
					if a.emojiOpen.Get() {
						return s.Palette.SurfaceHover
					}
					return s.Transparent
				}))
				emoji.OnHover(a.hoverEmoji)
				ui.Popover(emoji, a.emojiOpen, func(panel ui.Element) {
					panel.OnHover(a.hoverEmojiPanel)
					a.emojiPanel(panel)
				})
				send := ui.Button("").Style(sendButton).
					Label(i18n.T("chat.send")).
					Disabled(func() bool {
						return strings.TrimSpace(a.draft.Get()) == "" && a.editing.Get() == nil
					})
				send.Children(func() {
					ui.Box().Style(s.Width(24), s.Height(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Icon(iconSendFill).Style(s.Width(21), s.Height(21), s.TextColor(s.Palette.AccentText))
					})
				})
				send.OnClick(a.send)
			}, func() {
				ui.Box().Style(composerField, s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(i18n.T("chat.restrictedMediaOnly")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			})
		})
	})
}

func (a *App) composerAction(peer *model.Peer) string {
	if peer == nil {
		return "restricted"
	}
	if peer.Kind == model.PeerUser && peer.Blocked {
		return "unblock"
	}
	if peer.Kind == model.PeerChannel && peer.Left {
		return "join"
	}
	if peer.Kind == model.PeerChannel && peer.IsChannel && !peer.CanSendAnyMessage() {
		return "mute"
	}
	if peer.Kind == model.PeerUser && peer.IsBot && !peer.IsSelf && peer.CanSendAnyMessage() && a.botNeedsStart(peer) {
		return "startbot"
	}
	if !peer.CanSendAnyMessage() {
		return "restricted"
	}
	return ""
}

func (a *App) botNeedsStart(peer *model.Peer) bool {
	if peer == nil || peer.Kind != model.PeerUser || !peer.IsBot || peer.Blocked {
		return false
	}
	h := a.reg.Histories[peer.Key]
	return h != nil && h.Primed && len(h.Messages) == 0
}

func (a *App) composerActionBar(key model.PeerKey, peer *model.Peer, action string) {
	ui.Row().Style(composerBar, s.Justify(s.Center)).Children(func() {
		switch action {
		case "unblock":
			ui.PrimaryButton(i18n.T("contacts.unblock")).Style(composerActionButton).OnClick(func() {
				a.toggleBlockPeer(peer)
			})
		case "join":
			ui.PrimaryButton(i18n.T("chat.joinChannel")).Style(composerActionButton).OnClick(func() {
				a.joinFromComposer(peer)
			})
		case "mute":
			ui.Show(func() bool {
				d := a.reg.Dialog(key)
				if d != nil {
					d.Sig.Get()
				}
				return d != nil && d.Muted
			}, func() {
				ui.PrimaryButton(i18n.T("chat.unmute")).Style(composerActionButton).OnClick(func() {
					a.setNotifyPreset(peer.Key, 0)
				})
			}, func() {
				ui.PrimaryButton(i18n.T("chat.mute")).Style(composerActionButton).OnClick(func() {
					a.setNotifyPreset(peer.Key, len(notifyMutePresets)-1)
				})
			})
		case "startbot":
			ui.PrimaryButton(i18n.T("chat.startBot")).Style(composerActionButton).OnClick(func() {
				a.startBotFromComposer(peer)
			})
		default:
			ui.Text(i18n.T("chat.restrictedText")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		}
	})
}

func (a *App) joinFromComposer(peer *model.Peer) {
	if peer == nil {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	go func() {
		err := a.service.JoinPeer(peer)
		a.postUI(func() {
			if err != nil {
				a.toast(err.Error())
				return
			}
			peer.Left = false
			peer.IsDeleted = false
			peer.Touch()
			if a.hooks.Store != nil {
				a.hooks.Store.PersistPeers([]*model.Peer{peer})
			}
			a.service.GetFullPeer(peer)
		})
	}()
}

func (a *App) startBotFromComposer(peer *model.Peer) {
	if peer == nil {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.replyTo.Set(nil)
	a.editing.Set(nil)
	a.silent.Set(false)
	a.effectID.Set(0)
	a.draft.Set("/start")
	a.send()
}

func (a *App) composerModeBar() {
	ui.Row().Style(replyBar).Children(func() {
		ui.Box().Style(s.Width(2), s.Height(32), s.Radius(1), s.Background(theme.Accent))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(func() string {
				if a.editing.Get() != nil {
					return i18n.T("chat.editMessage")
				}
				if m := a.replyTo.Get(); m != nil {
					if from := a.reg.Peer(m.From); from != nil {
						return i18n.T("chat.replyTo") + " " + from.DisplayName()
					}
				}
				return i18n.T("chat.reply")
			}).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent), s.SingleLine(true))
			ui.Text(func() string {
				if m := a.editing.Get(); m != nil {
					return model.FirstLine(m.Text, 120)
				}
				if m := a.replyTo.Get(); m != nil {
					return model.FirstLine(a.messagePreview(m), 120)
				}
				return ""
			}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		a.iconButton(iconClose, 32, a.cancelComposerMode)
	})
}

func (a *App) iconButton(icon *ui.SVG, size float32, onClick func()) {
	a.iconButtonElement(icon, size, onClick)
}

func (a *App) menuIconButton(icon *ui.SVG, size float32, build func(*ui.Menu)) ui.Element {
	el := ui.Box().Style(
		s.Width(size), s.Height(size), s.Radius(size/2),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 90 * time.Millisecond}, Colors: true}),
	).Focusable().Role(ui.RoleMenuButton)
	if label := iconButtonLabel(icon); label != "" {
		el.Label(label).Tooltip(label)
	}
	el.Children(func() {
		ui.Icon(icon).Style(s.Width(19), s.Height(19), s.TextColor(s.Palette.TextMuted))
	})
	el.Menu(build)
	return el
}

func (a *App) iconButtonElement(icon *ui.SVG, size float32, onClick func()) ui.Element {
	el := ui.Box().Style(
		s.Width(size), s.Height(size), s.Radius(size/2),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Background(s.Transparent), s.Hover(s.Background(s.Palette.SurfaceHover)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 90 * time.Millisecond}, Colors: true}),
	).Focusable().Role(ui.RoleButton)
	if label := iconButtonLabel(icon); label != "" {
		el.Label(label).Tooltip(label)
	}
	return el.Children(func() {
		ui.Icon(icon).Style(s.Width(20), s.Height(20), s.TextColor(s.Palette.TextMuted))
	}).OnClick(onClick)
}

func iconButtonLabel(icon *ui.SVG) string {
	switch icon {
	case iconClose:
		return i18n.T("common.close")
	case iconBack:
		return i18n.T("chat.back")
	case iconSearch:
		return i18n.T("chat.search")
	case iconMenu:
		return i18n.T("menu.main")
	case iconMore:
		return i18n.T("common.more")
	case iconSidebar:
		return i18n.T("chat.info")
	case iconSend:
		return i18n.T("chat.send")
	case iconAttach:
		return i18n.T("chat.attach")
	case iconEmoji:
		return i18n.T("chat.emoji")
	case iconMute:
		return i18n.T("chat.notifications.mute")
	case iconVolume:
		return i18n.T("chat.audio")
	case iconPlay:
		return i18n.T("common.play")
	case iconPause:
		return i18n.T("common.pause")
	case iconDownload:
		return i18n.T("common.download")
	case iconDelete:
		return i18n.T("common.delete")
	case iconEdit:
		return i18n.T("common.edit")
	case iconUser:
		return i18n.T("common.user")
	case iconSettings:
		return i18n.T("menu.settings")
	case iconPhoto:
		return i18n.T("chat.photo")
	case iconPin:
		return i18n.T("chat.pin")
	case iconReply:
		return i18n.T("chat.reply")
	case iconForward:
		return i18n.T("chat.forward")
	case iconCopy:
		return i18n.T("chat.copy")
	case iconFile:
		return i18n.T("menu.files")
	case iconDown:
		return i18n.T("common.scrollDown")
	default:
		return ""
	}
}
