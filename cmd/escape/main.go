package main

import (
	"fmt"
	"os"

	"github.com/frappuccino2316/golang-escape-from-gravity/internal/ui"
)

func main() {
	if err := ui.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
