package editor

import (
	"github.com/ha1tch/bim/highlight"
)

// Mode represents the editor's current mode
type Mode int

const (
	ModeNormal Mode = iota
	ModeInsert
	ModeVisual
	ModeVisualLine
	ModeCommand
	ModeSearch
)

// String returns the mode name for display
func (m Mode) String() string {
	switch m {
	case ModeNormal:
		return "NORMAL"
	case ModeInsert:
		return "INSERT"
	case ModeVisual:
		return "VISUAL"
	case ModeVisualLine:
		return "V-LINE"
	case ModeCommand:
		return "COMMAND"
	case ModeSearch:
		return "SEARCH"
	default:
		return "UNKNOWN"
	}
}

// UndoState captures a snapshot for undo/redo
type UndoState struct {
	lines    []string
	cursorX  int
	cursorY  int
	modified bool
}

// Register holds yanked/deleted text
type Register struct {
	content  string
	linewise bool
}

// SearchState holds search-related state
type SearchState struct {
	Pattern   string
	Direction int // 1 = forward, -1 = backward
	Matches   []SearchMatch
	Current   int
}

// SearchMatch represents a single search match
type SearchMatch struct {
	Line   int
	Start  int
	End    int
}

// Config holds editor configuration
type Config struct {
	TabSize       int
	ShowLineNums  bool
	ColorScheme   string
	SyntaxEnabled bool
}

// DefaultConfig returns a default configuration
func DefaultConfig() Config {
	return Config{
		TabSize:       4,
		ShowLineNums:  true,
		ColorScheme:   "default",
		SyntaxEnabled: true,
	}
}

// TabTheme defines colors for the tab bar
type TabTheme struct {
	ActiveBg   uint32
	ActiveFg   uint32
	InactiveBg uint32
	InactiveFg uint32
	ModifiedFg uint32
}

// DefaultTabTheme provides default tab colors
var DefaultTabTheme = TabTheme{
	ActiveBg:   0x005f87, // Blue
	ActiveFg:   0xffffff, // White
	InactiveBg: 0x3a3a3a, // Dark gray
	InactiveFg: 0x808080, // Gray
	ModifiedFg: 0xffaf00, // Orange
}

// MonokaiTabTheme provides Monokai-style tab colors
var MonokaiTabTheme = TabTheme{
	ActiveBg:   0x49483e, // Monokai selection
	ActiveFg:   0xf8f8f2, // Monokai foreground
	InactiveBg: 0x272822, // Monokai background
	InactiveFg: 0x75715e, // Monokai comment
	ModifiedFg: 0xe6db74, // Monokai yellow
}

// BufferState holds all state for a single buffer
type BufferState struct {
	Buffer      *Buffer
	Highlighter *highlight.Highlighter
	CursorX     int
	CursorY     int
	ScrollX     int
	ScrollY     int
	UndoStack   []UndoState
	RedoStack   []UndoState
	VisualStart struct {
		X, Y int
	}
}

// NewBufferState creates a new buffer state
func NewBufferState() *BufferState {
	return &BufferState{
		Buffer:    NewBuffer(),
		UndoStack: make([]UndoState, 0, 100),
		RedoStack: make([]UndoState, 0, 100),
	}
}
