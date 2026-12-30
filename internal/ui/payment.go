package appui

import (
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
	graemtg "github.com/alimy/graem/internal/tg"
)

func (a *App) payInvoice(m *model.Message) {
	if m == nil || m.ID <= 0 || m.Out || a.service == nil {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	amount := invoiceAmount(m.Media.Currency, m.Media.TotalAmount)
	detail := m.Media.Title
	if detail == "" {
		detail = m.Media.Description
	}
	a.confirmAction(i18n.Tf("invoice.payConfirm", amount), detail, i18n.T("invoice.pay"), func() {
		a.runPayment(m, peer)
	})
}

func (a *App) unlockPaidMedia(m *model.Message) {
	if m == nil || m.ID <= 0 || m.Out || a.service == nil || m.Media.PaidStars <= 0 {
		return
	}
	peer := a.reg.Peer(m.Peer)
	if peer == nil {
		return
	}
	a.confirmAction(
		i18n.Tf("paid.unlockConfirm", m.Media.PaidStars),
		i18n.Tf("paid.unlockDetail", m.Media.PaidStars),
		i18n.T("paid.unlockAction"),
		func() { a.runPayment(m, peer) },
	)
}

func (a *App) runPayment(m *model.Message, peer *model.Peer) {
	if m == nil || peer == nil || a.service == nil {
		return
	}
	a.toast(i18n.T("invoice.paying"))
	msgID := m.ID
	go func() {
		err := a.service.PayMessage(peer, msgID)
		a.postUI(func() {
			if err != nil {
				a.toast(i18n.T("invoice.failed") + ": " + graemtg.FriendlyError(err))
				return
			}
			a.toast(i18n.T("invoice.paid"))
			if a.service != nil {
				a.service.RefreshMessages(peer, []int{msgID})
			}
		})
	}()
}
