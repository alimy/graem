package appui

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/alimy/graem/internal/config"
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
	"github.com/alimy/graem/internal/theme"
)

func (a *App) startCall(peer *model.Peer) {
	if peer == nil || peer.Kind != model.PeerUser || peer.IsSelf || a.service == nil || a.callOpen.Peek() {
		return
	}
	if !a.service.IsReady() {
		a.toast(i18n.T("auth.connecting"))
		return
	}
	a.callGen++
	a.callPeer.Set(peer)
	a.callState.Set(model.CallCalling)
	a.callIncoming.Set(false)
	a.callVideo.Set(false)
	a.callMuted.Set(false)
	a.callSeconds.Set(0)
	a.callSince = time.Now()
	a.openCallWindow()
	a.service.StartCall(peer)
}

func (a *App) openCallWindow() {
	a.callOpen.Set(true)
	a.updateCallRing()
	if a.hooks.OpenWindow != nil {
		if a.callWin == nil {
			a.callWin = a.hooks.OpenWindow(WindowSpec{
				Title:    config.AppDisplay + " · " + i18n.T("call.title"),
				Width:    360,
				Height:   520,
				OnClosed: a.callWindowClosed,
			}, a.callWindowView)
		} else {
			a.callWin.Focus()
		}
	}
}

func (a *App) closeCallWindow() {
	a.callGen++
	win := a.callWin
	a.callWin = nil
	a.callCtx = nil
	a.callOpen.Set(false)
	a.callState.Set(model.CallIdle)
	a.callSeconds.Set(0)
	a.updateCallRing()
	if win != nil {
		win.Close()
	}
}

func (a *App) callWindowClosed() {
	a.callWin = nil
	a.callCtx = nil
	state := a.callState.Peek()
	seconds := a.callSeconds.Peek()
	peer := a.callPeer.Peek()
	switch state {
	case model.CallIncoming:
		if a.service != nil {
			a.service.RejectCall()
		}
	case model.CallIdle, model.CallEnded:
	default:
		if a.service != nil {
			a.service.EndCall()
		}
	}
	a.callGen++
	a.callOpen.Set(false)
	a.callState.Set(model.CallIdle)
	a.callSeconds.Set(0)
	a.updateCallRing()
	if state == model.CallConnected && seconds > 0 {
		a.openCallRating(peer, seconds)
	}
}

func (a *App) OnIncomingCall(peer *model.Peer, video bool) {
	if peer == nil {
		return
	}
	if a.callOpen.Peek() {
		return
	}
	a.callGen++
	a.callPeer.Set(peer)
	a.callState.Set(model.CallIncoming)
	a.callIncoming.Set(true)
	a.callVideo.Set(video)
	a.callMuted.Set(false)
	a.callSeconds.Set(0)
	a.openCallWindow()
}

func (a *App) OnCallState(peer *model.Peer, state model.CallState, err error) {
	if peer == nil {
		return
	}
	current := a.callPeer.Peek()
	if current == nil || current.Key != peer.Key {
		return
	}
	if state == model.CallConnected {
		a.callSince = time.Now()
		a.callSeconds.Set(0)
		a.tickCall(a.callGen)
	}
	wasConnected := a.callState.Peek() == model.CallConnected
	seconds := a.callSeconds.Peek()
	a.callState.Set(state)
	a.updateCallRing()
	if state == model.CallEnded {
		if err != nil {
			a.toast(i18n.T("call.failed") + ": " + graemtg.FriendlyError(err))
		}
		a.closeCallWindow()
		if wasConnected && seconds > 0 && err == nil {
			a.openCallRating(peer, seconds)
		}
	}
}

func (a *App) tickCall(gen int) {
	if a.ctx == nil {
		return
	}
	a.ctx.After(time.Second, func() {
		if gen != a.callGen || !a.callOpen.Peek() || a.callState.Peek() != model.CallConnected {
			return
		}
		seconds := int(time.Since(a.callSince).Seconds())
		a.callSeconds.Set(seconds)
		a.tickCall(gen)
	})
}

func (a *App) acceptCall() {
	if a.service == nil {
		return
	}
	a.callState.Set(model.CallConnecting)
	a.callIncoming.Set(false)
	a.updateCallRing()
	a.service.AcceptCall()
}

func (a *App) rejectCall() {
	if a.service != nil {
		a.service.RejectCall()
	}
	a.closeCallWindow()
}

func (a *App) endCall() {
	state := a.callState.Peek()
	seconds := a.callSeconds.Peek()
	peer := a.callPeer.Peek()
	if a.service != nil {
		a.service.EndCall()
	}
	a.closeCallWindow()
	if state == model.CallConnected && seconds > 0 {
		a.openCallRating(peer, seconds)
	}
}

func (a *App) callDialog() {
	if a.hooks.OpenWindow != nil {
		return
	}
	ui.Dialog(a.callOpen, func(panel ui.Element) {
		panel.Label(i18n.T("call.title"))
		panel.Style(s.Width(s.Percent(92)), s.MaxWidth(360), s.Padding(22), s.Gap(12), s.Align(s.Center))
		a.callContent()
	})
}

func (a *App) callWindowView() {
	c := ui.Current()
	a.callCtx = c
	theme.ApplyAccent(c, a.cfg.Theme, a.cloudAccent())
	a.applyMotion(c)
	c.SetZoom(float32(a.cfg.UIScale))
	ui.Shortcut(0, ui.KeyEscape, func() {
		if a.callState.Peek() == model.CallIncoming {
			a.rejectCall()
		} else {
			a.endCall()
		}
	})
	a.callContent()
}

func (a *App) callContent() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(20)).Children(func() {
		ui.Dynamic(func() {
			peer := a.callPeer.Get()
			if peer != nil {
				peer.Sig.Get()
				a.avatarView(peer, 120)
			}
			ui.Text(func() string {
				if peer != nil {
					peer.Sig.Get()
					return peer.DisplayName()
				}
				return i18n.T("call.title")
			}).Style(s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.TextAlign(s.Center))
			ui.Text(func() string { return a.callStateLabel() }).Style(
				s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center),
			)
		})
		ui.Dynamic(func() {
			incoming := a.callIncoming.Get()
			state := a.callState.Get()
			if incoming || state == model.CallIncoming {
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					ui.Button(i18n.T("call.decline")).OnClick(a.rejectCall)
					ui.PrimaryButton(i18n.T("call.accept")).OnClick(a.acceptCall)
				})
				return
			}
			if state == model.CallIdle || state == model.CallEnded {
				return
			}
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				label := i18n.T("call.mute")
				if a.callMuted.Get() {
					label = i18n.T("call.unmute")
				}
				ui.Button(label).OnClick(func() {
					a.callMuted.Set(!a.callMuted.Get())
				})
				end := ui.Button(i18n.T("call.end")).OnClick(a.endCall)
				end.Style(s.Background(s.Palette.Danger), s.TextColor(s.RGB(255, 255, 255)))
			})
		})
	})
}

func (a *App) callStateLabel() string {
	switch a.callState.Get() {
	case model.CallIncoming:
		if a.callVideo.Get() {
			return i18n.T("call.videoIncoming")
		}
		return i18n.T("call.incoming")
	case model.CallCalling:
		return i18n.T("call.calling")
	case model.CallConnecting:
		return i18n.T("call.connecting")
	case model.CallConnected:
		return i18n.T("call.connected") + " · " + fmt.Sprintf("%02d:%02d", a.callSeconds.Get()/60, a.callSeconds.Get()%60)
	case model.CallEnded:
		return i18n.T("call.ended")
	default:
		return ""
	}
}

func (a *App) updateCallRing() {
	if a.hooks.CallRing == nil {
		return
	}
	state := a.callState.Peek()
	on := a.callOpen.Peek() && (state == model.CallIncoming || state == model.CallCalling)
	a.hooks.CallRing(on, a.callVolume.Peek())
}
