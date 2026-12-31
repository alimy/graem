package app

import (
	"log"
	"runtime"

	"github.com/alimy/graem/assets"
	"github.com/egoist/mygo/ui"
)

func registerFonts() {
	if runtime.GOOS == "darwin" {
		return
	}
	if err := ui.RegisterFont(assets.RaiseSans, "Raise Sans"); err != nil {
		log.Println("font:", err)
	}
}
