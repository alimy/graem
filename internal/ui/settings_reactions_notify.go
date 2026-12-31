package appui

import (
	"github.com/alimy/graem/internal/i18n"
	"github.com/alimy/graem/internal/model"
)

func (a *App) ensureReactionsNotifyLoaded() {
	if a.reactionNotifyLoaded || a.reactionNotifyLoading.Peek() {
		return
	}
	a.loadReactionsNotify()
}

func (a *App) loadReactionsNotify() {
	if a.service == nil {
		return
	}
	a.reactionNotifyLoading.Set(true)
	a.reactionNotifyErr.Set("")
	go func() {
		settings, err := a.service.LoadReactionsNotifySettings()
		a.postUI(func() {
			a.reactionNotifyLoading.Set(false)
			if err != nil {
				a.reactionNotifyErr.Set(err.Error())
				return
			}
			a.reactionApplying = true
			a.reactionNotify.Set(settings)
			a.reactionPreviews.Set(settings.ShowPreviews)
			a.reactionApplying = false
			a.reactionNotifyLoaded = true
		})
	}()
}

func (a *App) retryReactionsNotify() {
	a.reactionNotifyLoaded = false
	a.loadReactionsNotify()
}

func (a *App) setReactionNotifyFrom(field, value string) {
	settings := a.reactionNotify.Peek()
	from := model.ParseReactionNotifyFrom(value)
	switch field {
	case "messages":
		settings.MessagesFrom = from
	case "stories":
		settings.StoriesFrom = from
	case "polls":
		settings.PollVotesFrom = from
	}
	settings.ShowPreviews = a.reactionPreviews.Peek()
	a.reactionNotify.Set(settings)
	if a.service != nil {
		a.service.SetReactionsNotifySettings(settings)
	}
}

func (a *App) setReactionNotifyPreviews(on bool) {
	settings := a.reactionNotify.Peek()
	settings.ShowPreviews = on
	a.reactionNotify.Set(settings)
	if a.service != nil {
		a.service.SetReactionsNotifySettings(settings)
	}
}

func (a *App) reactionNotifyOptions() []settingsChoice {
	return []settingsChoice{
		{"none", i18n.T("settings.notifications.reactionNone")},
		{"contacts", i18n.T("settings.notifications.reactionContacts")},
		{"all", i18n.T("settings.notifications.reactionAll")},
	}
}
