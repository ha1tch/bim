// bimt - a tiled terminal window manager
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/ha1tch/bim/editor"
	"github.com/ha1tch/bim/tilemanager"
)

func main() {
	// Handle --version / -v flag
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Printf("bimt version %s\n", editor.Version)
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

	// Set default style
	screen.SetStyle(tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorWhite))
	screen.EnableMouse()
	screen.Clear()

	// Create tile manager
	mgr := tilemanager.NewManager(screen)

	// Create initial welcome pane (text viewer is lighter than terminal)
	welcome := `Welcome to bimt - Tiled Terminal Manager

Commands (press Alt+Space or F1 to activate window mode):

  Pane Creation:
    v - Split vertical (creates terminal)
    s - Split horizontal (creates terminal)
    t - New terminal in current pane
    e - New native editor in current pane
    E - Split and create native editor
    b - Spawn bim subprocess (legacy)

  Navigation:
    h/j/k/l or arrows - Navigate between panes

  Management:
    c - Close current pane
    w - Toggle debug window
    Esc - Cancel window mode

  Global:
    Ctrl+C - Quit bimt
    Alt+d  - Toggle debug overlay

The native editor (e/E) runs in-process with full vim-like
editing. Terminals (v/s/t) spawn a shell with PTY support.

Press Alt+Space then 't' to create a terminal in this pane,
or 'e' to create an editor.`

	mgr.AddPane(tilemanager.NewTextViewer("Welcome", welcome))

	// Set up quit handler
	mgr.SetOnQuit(func() {
		screen.Fini()
	})

	// Asynchronous event polling (like the original)
	go func() {
		for mgr.IsRunning() {
			ev := screen.PollEvent()
			if ev == nil {
				break
			}
			mgr.HandleEvent(ev)
		}
	}()

	// Main render loop - runs at ~20fps (50ms intervals) like the original
	for mgr.IsRunning() {
		// Check mode timeout
		mgr.CheckModeTimeout()

		// Draw screen
		mgr.Draw()

		// Sleep to maintain consistent frame rate
		time.Sleep(50 * time.Millisecond)
	}
}
