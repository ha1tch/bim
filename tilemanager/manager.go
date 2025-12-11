// Package tilemanager provides a tiled window manager for terminal applications.
package tilemanager

import (
	"sync"
	"time"

	"github.com/gdamore/tcell/v2"
)

// Constants
const (
	MinPaneWidth  = 12
	MinPaneHeight = 6
)

// Viewer interface - all pane content types must implement this
type Viewer interface {
	// Draw renders the viewer content to the screen
	Draw(screen tcell.Screen, x, y, width, height int)

	// HandleKey processes keyboard input; returns true if handled
	HandleKey(ev *tcell.EventKey) bool

	// Title returns a display title for this viewer
	Title() string

	// Close cleans up any resources
	Close()

	// NeedsDraw returns true if the viewer needs to be redrawn
	NeedsDraw() bool

	// SetNeedsDraw marks the viewer as needing redraw
	SetNeedsDraw(need bool)
}

// Pane represents a single pane in the tiled layout
type Pane struct {
	// Canonical position (0-1000 range for proportional layout)
	CanonicalX      int
	CanonicalY      int
	CanonicalWidth  int
	CanonicalHeight int

	// Actual screen coordinates
	X      int
	Y      int
	Width  int
	Height int

	// Content
	Viewer Viewer

	// Identity
	ID int
}

// WindowMode represents the window manager state
type WindowMode int

const (
	WindowModeOff WindowMode = iota
	WindowModeWaiting
	WindowModeMenu
)

// SplitDirection represents how to split a pane
type SplitDirection int

const (
	SplitVertical SplitDirection = iota
	SplitHorizontal
)

// DebugMessage holds a debug log entry
type DebugMessage struct {
	Time    string
	Message string
}

// Manager is the main tiled window manager
type Manager struct {
	screen tcell.Screen
	panes  []*Pane
	active int
	nextID int

	// Window mode state
	mode         WindowMode
	modeStart    int64        // Timestamp when mode changed
	menuDelay    int64        // Milliseconds to wait before showing menu
	modeMutex    sync.Mutex   // Protects mode transitions
	pendingTimer *time.Timer  // Timer for menu popup

	// Screen dimensions
	width  int
	height int

	// Debug window
	showDebug     bool
	debugMessages []DebugMessage

	// Running state
	running bool

	// Callbacks
	onQuit func()
}

// NewManager creates a new tiled window manager
func NewManager(screen tcell.Screen) *Manager {
	w, h := screen.Size()

	m := &Manager{
		screen:        screen,
		panes:         make([]*Pane, 0),
		active:        0,
		nextID:        1,
		mode:          WindowModeOff,
		menuDelay:     600, // 600ms default
		width:         w,
		height:        h,
		debugMessages: make([]DebugMessage, 0, 20),
		running:       true,
	}

	return m
}

// AddPane adds a new pane with the given viewer
func (m *Manager) AddPane(viewer Viewer) *Pane {
	pane := &Pane{
		ID:     m.nextID,
		Viewer: viewer,
	}
	m.nextID++

	if len(m.panes) == 0 {
		// First pane takes full screen
		pane.CanonicalX = 0
		pane.CanonicalY = 0
		pane.CanonicalWidth = 1000
		pane.CanonicalHeight = 1000
	}

	m.panes = append(m.panes, pane)
	m.active = len(m.panes) - 1

	m.updateLayout()
	return pane
}

// ActivePane returns the currently active pane
func (m *Manager) ActivePane() *Pane {
	if m.active >= 0 && m.active < len(m.panes) {
		return m.panes[m.active]
	}
	return nil
}

// PaneCount returns the number of panes
func (m *Manager) PaneCount() int {
	return len(m.panes)
}

// IsRunning returns whether the manager is still running
func (m *Manager) IsRunning() bool {
	return m.running
}

// Quit signals the manager to quit
func (m *Manager) Quit() {
	m.running = false
	if m.onQuit != nil {
		m.onQuit()
	}
}

// SetOnQuit sets a callback for when the manager quits
func (m *Manager) SetOnQuit(fn func()) {
	m.onQuit = fn
}

// GetScreen returns the tcell screen
func (m *Manager) GetScreen() tcell.Screen {
	return m.screen
}

// GetMode returns the current window mode
func (m *Manager) GetMode() WindowMode {
	return m.mode
}

// SetMode sets the window mode
func (m *Manager) SetMode(mode WindowMode) {
	m.mode = mode
}

// ToggleDebug toggles the debug window
func (m *Manager) ToggleDebug() {
	m.showDebug = !m.showDebug
}

// AddDebugMessage adds a message to the debug log
func (m *Manager) AddDebugMessage(msg string) {
	m.debugMessages = append(m.debugMessages, DebugMessage{
		Time:    "now", // Could add actual timestamp
		Message: msg,
	})

	// Keep only last 20 messages
	if len(m.debugMessages) > 20 {
		m.debugMessages = m.debugMessages[1:]
	}
}

// updateLayout recalculates actual screen positions from canonical positions
func (m *Manager) updateLayout() {
	for _, pane := range m.panes {
		pane.X = (pane.CanonicalX * m.width) / 1000
		pane.Y = (pane.CanonicalY * m.height) / 1000
		pane.Width = (pane.CanonicalWidth * m.width) / 1000
		pane.Height = (pane.CanonicalHeight * m.height) / 1000

		// Ensure minimum sizes
		if pane.Width < MinPaneWidth {
			pane.Width = MinPaneWidth
		}
		if pane.Height < MinPaneHeight {
			pane.Height = MinPaneHeight
		}
	}
}

// UpdateSize handles screen resize
func (m *Manager) UpdateSize(width, height int) {
	m.width = width
	m.height = height
	m.updateLayout()
}

// GetSize returns the current screen dimensions
func (m *Manager) GetSize() (int, int) {
	return m.width, m.height
}
