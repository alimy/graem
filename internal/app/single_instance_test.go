package app

import "testing"

func TestFocusMainWindowWithoutWindow(t *testing.T) {
	// Ensure the second-instance focus path is safe before the UI starts.
	a := &App{}
	a.focusMainWindow()
}
