package main

import (
	"fmt"
	"os"

	"github.com/alimy/graem/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "graem:", err)
		os.Exit(1)
	}
}
