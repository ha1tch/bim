package tilemanager

import (
	"time"

	"github.com/gdamore/tcell/v2"
)

// TimerEvent is a custom event for menu timeout
type TimerEvent struct {
	tcell.EventTime
}

// HandleEvent processes a tcell event
func (m *Manager) HandleEvent(ev tcell.Event) {
	switch ev := ev.(type) {
	case *tcell.EventKey:
		m.handleKeyEvent(ev)
	case *tcell.EventResize:
		w, h := ev.Size()
		m.UpdateSize(w, h)
		m.screen.Sync()
	case *TimerEvent:
		m.handleTimerEvent()
	}
}

// handleKeyEvent processes keyboard input
func (m *Manager) handleKeyEvent(ev *tcell.EventKey) {
	// Handle Ctrl+C to quit (always active)
	if ev.Key() == tcell.KeyCtrlC {
		m.Quit()
		return
	}

	// Debug overlay toggle (only when not in window manager mode)
	if m.mode == WindowModeOff && ev.Key() == tcell.KeyRune && ev.Rune() == 'd' && ev.Modifiers() == tcell.ModAlt {
		m.ToggleDebug()
		return
	}

	// Window manager activation - ONLY trigger on actual Alt+Space or F1
	altSpaceDetected := false
	if ev.Key() == tcell.KeyRune && ev.Modifiers() == tcell.ModAlt && ev.Rune() == ' ' {
		altSpaceDetected = true
	}
	if ev.Key() == tcell.KeyCtrlSpace {
		altSpaceDetected = true
	}
	if ev.Key() == tcell.KeyRune && ev.Rune() == '\u00A0' {
		altSpaceDetected = true
	}

	// FIXED: Only activate window manager on explicit Alt+Space or F1
	if altSpaceDetected || ev.Key() == tcell.KeyF1 {
		m.handleWindowTrigger(ev)
		return
	}

	// FIXED: Only handle subsequent keys if window manager is actually in waiting/menu mode
	if m.mode == WindowModeWaiting || m.mode == WindowModeMenu {
		m.handleMenuKey(ev)
		return
	}

	// Forward event to active pane viewer
	active := m.ActivePane()
	if active != nil && active.Viewer != nil {
		active.Viewer.HandleKey(ev)
	}
}

// handleWindowTrigger handles the Alt+Space or F1 press
func (m *Manager) handleWindowTrigger(ev *tcell.EventKey) {
	m.modeMutex.Lock()
	defer m.modeMutex.Unlock()

	if m.mode == WindowModeOff {
		m.enterWindowModeUnsafe()
	} else if m.mode == WindowModeWaiting {
		// Second press - show menu immediately
		m.cancelTimerUnsafe()
		m.mode = WindowModeMenu
	} else if m.mode == WindowModeMenu {
		// Toggle off
		m.mode = WindowModeOff
	}
}

// enterWindowModeUnsafe enters window mode (must be called with mutex held)
func (m *Manager) enterWindowModeUnsafe() {
	m.mode = WindowModeWaiting
	m.modeStart = time.Now().UnixMilli()
	m.AddDebugMessage("-- WINDOW -- (waiting for command or 600ms timer...)")

	// Start timer for menu popup
	m.pendingTimer = time.AfterFunc(time.Duration(m.menuDelay)*time.Millisecond, func() {
		m.screen.PostEvent(&TimerEvent{})
	})
}

// handleTimerEvent handles the timer expiration
func (m *Manager) handleTimerEvent() {
	m.modeMutex.Lock()
	defer m.modeMutex.Unlock()

	if m.mode == WindowModeWaiting {
		m.mode = WindowModeMenu
		m.AddDebugMessage("Window menu active - press v/s/h/j/k/l/c/w/x or arrows")
	}
}

// CheckModeTimeout checks if waiting mode should transition to menu mode
func (m *Manager) CheckModeTimeout() {
	m.modeMutex.Lock()
	defer m.modeMutex.Unlock()

	if m.mode == WindowModeWaiting {
		elapsed := time.Now().UnixMilli() - m.modeStart
		if elapsed >= m.menuDelay {
			m.mode = WindowModeMenu
		}
	}
}

// cancelTimerUnsafe cancels any pending timer (must be called with mutex held)
func (m *Manager) cancelTimerUnsafe() {
	if m.pendingTimer != nil {
		m.pendingTimer.Stop()
		m.pendingTimer = nil
	}
}

// handleMenuKey processes keys in window manager mode
func (m *Manager) handleMenuKey(ev *tcell.EventKey) {
	m.modeMutex.Lock()
	defer m.modeMutex.Unlock()

	// Cancel any pending timer
	m.cancelTimerUnsafe()

	// If we were waiting, transition to menu mode for immediate command processing
	if m.mode == WindowModeWaiting {
		m.mode = WindowModeMenu
	}

	key := ev.Key()
	ch := ev.Rune()

	// Escape cancels
	if key == tcell.KeyEscape {
		m.mode = WindowModeOff
		m.AddDebugMessage("Window mode cancelled")
		return
	}

	// Arrow key navigation
	switch key {
	case tcell.KeyLeft:
		m.mode = WindowModeOff
		m.modeMutex.Unlock()
		m.NavigateLeft()
		m.modeMutex.Lock()
		return
	case tcell.KeyRight:
		m.mode = WindowModeOff
		m.modeMutex.Unlock()
		m.NavigateRight()
		m.modeMutex.Lock()
		return
	case tcell.KeyUp:
		m.mode = WindowModeOff
		m.modeMutex.Unlock()
		m.NavigateUp()
		m.modeMutex.Lock()
		return
	case tcell.KeyDown:
		m.mode = WindowModeOff
		m.modeMutex.Unlock()
		m.NavigateDown()
		m.modeMutex.Lock()
		return
	}

	// Letter commands
	if key == tcell.KeyRune {
		switch ch {
		case 'v':
			m.mode = WindowModeOff
			m.modeMutex.Unlock()
			m.splitVerticalWithTerminal()
			m.modeMutex.Lock()
			return
		case 's':
			m.mode = WindowModeOff
			m.modeMutex.Unlock()
			m.splitHorizontalWithTerminal()
			m.modeMutex.Lock()
			return
		case 't':
			m.mode = WindowModeOff
			m.modeMutex.Unlock()
			m.createTerminalInActivePane()
			m.modeMutex.Lock()
			return
		case 'e':
			// 'e' creates native editor in active pane
			m.mode = WindowModeOff
			m.modeMutex.Unlock()
			m.createEditorInActivePane("")
			m.modeMutex.Lock()
			return
		case 'E':
			// 'E' splits and creates native editor
			m.mode = WindowModeOff
			m.modeMutex.Unlock()
			m.splitWithEditor()
			m.modeMutex.Lock()
			return
		case 'b':
			// 'b' spawns bim as subprocess (legacy)
			m.mode = WindowModeOff
			m.modeMutex.Unlock()
			m.createBimInActivePane("")
			m.modeMutex.Lock()
			return
		case 'c':
			m.mode = WindowModeOff
			m.modeMutex.Unlock()
			m.ClosePane()
			m.modeMutex.Lock()
			return
		case 'w':
			m.mode = WindowModeOff
			m.ToggleDebug()
			return
		case 'h':
			m.mode = WindowModeOff
			m.modeMutex.Unlock()
			m.NavigateLeft()
			m.modeMutex.Lock()
			return
		case 'j':
			m.mode = WindowModeOff
			m.modeMutex.Unlock()
			m.NavigateDown()
			m.modeMutex.Lock()
			return
		case 'k':
			m.mode = WindowModeOff
			m.modeMutex.Unlock()
			m.NavigateUp()
			m.modeMutex.Lock()
			return
		case 'l':
			m.mode = WindowModeOff
			m.modeMutex.Unlock()
			m.NavigateRight()
			m.modeMutex.Lock()
			return
		}
	}
}

// splitVerticalWithTerminal splits vertically and creates a terminal
func (m *Manager) splitVerticalWithTerminal() {
	term, err := NewTerminalViewer("")
	if err != nil {
		m.AddDebugMessage("Failed to create terminal: " + err.Error())
		text := NewTextViewer("Error", "Failed to create terminal:\n"+err.Error())
		m.SplitPane(SplitVertical, text)
		return
	}
	m.SplitPane(SplitVertical, term)
	m.AddDebugMessage("Split vertical with terminal")
}

// splitHorizontalWithTerminal splits horizontally and creates a terminal
func (m *Manager) splitHorizontalWithTerminal() {
	term, err := NewTerminalViewer("")
	if err != nil {
		m.AddDebugMessage("Failed to create terminal: " + err.Error())
		text := NewTextViewer("Error", "Failed to create terminal:\n"+err.Error())
		m.SplitPane(SplitHorizontal, text)
		return
	}
	m.SplitPane(SplitHorizontal, term)
	m.AddDebugMessage("Split horizontal with terminal")
}

// createTerminalInActivePane replaces active pane content with terminal
func (m *Manager) createTerminalInActivePane() {
	active := m.ActivePane()
	if active == nil {
		return
	}

	// Close existing viewer
	if active.Viewer != nil {
		active.Viewer.Close()
	}

	// Create new terminal
	term, err := NewTerminalViewer("")
	if err != nil {
		m.AddDebugMessage("Failed to create terminal: " + err.Error())
		active.Viewer = NewTextViewer("Error", "Failed to create terminal:\n"+err.Error())
		return
	}
	active.Viewer = term
	m.AddDebugMessage("Terminal created in active pane")
}

// createBimInActivePane replaces active pane content with bim editor
func (m *Manager) createBimInActivePane(filename string) {
	active := m.ActivePane()
	if active == nil {
		return
	}

	// Close existing viewer
	if active.Viewer != nil {
		active.Viewer.Close()
	}

	// Create new bim viewer
	bim, err := NewBimViewer(filename)
	if err != nil {
		m.AddDebugMessage("Failed to create bim: " + err.Error())
		active.Viewer = NewTextViewer("Error", "Failed to start bim:\n"+err.Error()+"\nMake sure bim is installed and in PATH")
		return
	}
	active.Viewer = bim
	m.AddDebugMessage("Bim editor created in active pane")
}

// createEditorInActivePane replaces active pane content with native editor
func (m *Manager) createEditorInActivePane(filename string) {
	active := m.ActivePane()
	if active == nil {
		return
	}

	// Close existing viewer
	if active.Viewer != nil {
		active.Viewer.Close()
	}

	// Create new editor viewer
	var ev *EditorViewer
	var err error

	if filename != "" {
		ev, err = NewEditorViewerWithFile(filename)
		if err != nil {
			m.AddDebugMessage("Failed to open file: " + err.Error())
			ev = NewEditorViewer()
		}
	} else {
		ev = NewEditorViewer()
	}

	active.Viewer = ev
	m.AddDebugMessage("Native editor created in active pane")
}

// splitWithEditor splits the active pane and creates a native editor
func (m *Manager) splitWithEditor() {
	ev := NewEditorViewer()
	m.SplitPane(SplitVertical, ev)
	m.AddDebugMessage("Split vertical with native editor")
}
