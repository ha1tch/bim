// bim - a vim-like terminal text editor
package main

import (
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"
	"github.com/ha1tch/bim/editor"
)

func main() {
	// Handle --version / -v flag
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Printf("bim version %s\n", editor.Version)
		os.Exit(0)
	}

	// Initialize tcell screen
	screen, err := tcell.NewScreen()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating screen: %v\n", err)
		os.Exit(1)
	}

	if err := screen.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing screen: %v\n", err)
		os.Exit(1)
	}
	defer screen.Fini()

	// Enable mouse support (optional)
	screen.EnableMouse()

	// Create editor
	ed := editor.New(screen)

	// Open files from command line arguments
	args := os.Args[1:]
	if len(args) > 0 {
		// Open the first file, replacing the initial empty buffer
		if err := ed.OpenFileReplace(args[0]); err != nil {
			ed.SetStatus(fmt.Sprintf("Error opening %s: %v", args[0], err), true)
		}
		// Open additional files in new buffers
		for _, filename := range args[1:] {
			if err := ed.OpenFile(filename); err != nil {
				ed.SetStatus(fmt.Sprintf("Error opening %s: %v", filename, err), true)
			}
		}
		ed.SwitchToBuffer(0)
	}

	// Main event loop
	for ed.IsRunning() {
		// Draw screen
		ed.Draw()

		// Wait for event
		ev := screen.PollEvent()
		if ev == nil {
			continue
		}

		// Handle event
		ed.HandleEvent(ev)
	}
}
