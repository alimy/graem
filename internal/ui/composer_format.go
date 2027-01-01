package appui

func (a *App) wrapComposerSelection(prefix, suffix string) {
	text := a.draft.Peek()
	runes := []rune(text)
	start, end := 0, len(runes)
	if a.composerArea != nil && a.composerArea.Valid() {
		start, end = a.composerArea.TextSelection()
	}
	if start < 0 {
		start = 0
	}
	if end < start {
		end = start
	}
	if start > len(runes) {
		start = len(runes)
	}
	if end > len(runes) {
		end = len(runes)
	}
	selected := string(runes[start:end])
	replacement := prefix + selected + suffix
	if a.composerArea != nil && a.composerArea.Valid() {
		a.composerArea.ReplaceText(start, end, replacement)
		before := start + len([]rune(prefix))
		a.composerArea.SetTextSelection(before, before+len([]rune(selected)))
	} else {
		a.draft.Set(string(runes[:start]) + replacement + string(runes[end:]))
	}
	a.focusComposer()
}

func (a *App) boldSelection()      { a.wrapComposerSelection("**", "**") }
func (a *App) italicSelection()    { a.wrapComposerSelection("_", "_") }
func (a *App) underlineSelection() { a.wrapComposerSelection("__", "__") }
func (a *App) strikeSelection()    { a.wrapComposerSelection("~~", "~~") }
func (a *App) spoilerSelection()   { a.wrapComposerSelection("||", "||") }
func (a *App) codeSelection()      { a.wrapComposerSelection("`", "`") }
func (a *App) linkSelection()      { a.wrapComposerSelection("[", "](https://)") }
