package editor

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
	"github.com/ha1tch/bim/highlight"
)

const (
	// Version is the current bim version
	Version = "0.0.1"

	MaxUndoStates = 100
)

// Editor is the main editor structure
type Editor struct {
	screen tcell.Screen
	config Config

	// Buffer management
	buffers         []*BufferState
	currentBuffer   int
	alternateBuffer int // For Ctrl+^ (switch to alternate buffer)

	// Current mode
	mode Mode

	// Pending key for multi-key commands (e.g., 'g' prefix)
	pendingKey rune

	// Command/search input
	commandBuffer string
	searchState   SearchState

	// Registers (a-z, 0-9, ")
	registers map[rune]*Register

	// Status message
	statusMessage string
	statusError   bool

	// Screen dimensions
	width  int
	height int

	// Tab bar height
	tabBarHeight int

	// Running state
	running bool
}

// New creates a new Editor instance
func New(screen tcell.Screen) *Editor {
	w, h := screen.Size()

	e := &Editor{
		screen:        screen,
		config:        DefaultConfig(),
		buffers:       make([]*BufferState, 0),
		currentBuffer: 0,
		mode:          ModeNormal,
		registers:     make(map[rune]*Register),
		width:         w,
		height:        h,
		tabBarHeight:  1,
		running:       true,
		statusMessage: "bim - the barely improved editor / godspeed bram molenaar.",
	}

	// Create initial buffer
	e.NewBuffer()

	return e
}

// NewBuffer creates a new empty buffer
func (e *Editor) NewBuffer() {
	bs := NewBufferState()

	// Set up highlighter with default scheme
	lang := &highlight.PlainTextLanguage{}
	scheme := highlight.GetScheme(e.config.ColorScheme)
	bs.Highlighter = highlight.NewHighlighter(lang, scheme)

	e.buffers = append(e.buffers, bs)
	e.currentBuffer = len(e.buffers) - 1
}

// OpenFile opens a file in a new buffer
func (e *Editor) OpenFile(filename string) error {
	bs := NewBufferState()

	err := bs.Buffer.LoadFromFile(filename)
	if err != nil {
		return err
	}

	// Detect language and set up highlighter
	lang := highlight.DetectLanguage(filename)
	scheme := highlight.GetScheme(e.config.ColorScheme)
	bs.Highlighter = highlight.NewHighlighter(lang, scheme)

	e.buffers = append(e.buffers, bs)
	e.currentBuffer = len(e.buffers) - 1

	e.SetStatus(fmt.Sprintf("Opened: %s", filename), false)
	return nil
}

// OpenFileReplace opens a file, replacing the current buffer if it's empty and unmodified
func (e *Editor) OpenFileReplace(filename string) error {
	bs := e.CurrentBuffer()

	// Check if current buffer is empty and unmodified - if so, replace it
	if bs != nil && !bs.Buffer.IsModified() && bs.Buffer.LineCount() <= 1 {
		line := bs.Buffer.GetLine(0)
		if line == "" {
			// Replace current buffer
			err := bs.Buffer.LoadFromFile(filename)
			if err != nil {
				return err
			}

			// Detect language and set up highlighter
			lang := highlight.DetectLanguage(filename)
			scheme := highlight.GetScheme(e.config.ColorScheme)
			bs.Highlighter = highlight.NewHighlighter(lang, scheme)

			e.SetStatus(fmt.Sprintf("Opened: %s", filename), false)
			return nil
		}
	}

	// Otherwise open in a new buffer
	return e.OpenFile(filename)
}

// CurrentBuffer returns the current buffer state
func (e *Editor) CurrentBuffer() *BufferState {
	if e.currentBuffer >= 0 && e.currentBuffer < len(e.buffers) {
		return e.buffers[e.currentBuffer]
	}
	return nil
}

// SetStatus sets the status message
func (e *Editor) SetStatus(msg string, isError bool) {
	e.statusMessage = msg
	e.statusError = isError
}

// GetMode returns the current mode
func (e *Editor) GetMode() Mode {
	return e.mode
}

// SetMode sets the current mode
func (e *Editor) SetMode(mode Mode) {
	e.mode = mode
}

// IsRunning returns whether the editor is still running
func (e *Editor) IsRunning() bool {
	return e.running
}

// Quit signals the editor to quit
func (e *Editor) Quit() {
	e.running = false
}

// SaveUndo saves current state to undo stack
func (e *Editor) SaveUndo() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	state := UndoState{
		lines:    bs.Buffer.GetLines(),
		cursorX:  bs.CursorX,
		cursorY:  bs.CursorY,
		modified: bs.Buffer.IsModified(),
	}

	bs.UndoStack = append(bs.UndoStack, state)

	// Limit undo stack size
	if len(bs.UndoStack) > MaxUndoStates {
		bs.UndoStack = bs.UndoStack[1:]
	}

	// Clear redo stack on new action
	bs.RedoStack = bs.RedoStack[:0]
}

// Undo reverts to the previous state
func (e *Editor) Undo() {
	bs := e.CurrentBuffer()
	if bs == nil || len(bs.UndoStack) == 0 {
		e.SetStatus("Already at oldest change", true)
		return
	}

	// Save current state to redo stack
	currentState := UndoState{
		lines:    bs.Buffer.GetLines(),
		cursorX:  bs.CursorX,
		cursorY:  bs.CursorY,
		modified: bs.Buffer.IsModified(),
	}
	bs.RedoStack = append(bs.RedoStack, currentState)

	// Pop from undo stack
	state := bs.UndoStack[len(bs.UndoStack)-1]
	bs.UndoStack = bs.UndoStack[:len(bs.UndoStack)-1]

	// Restore state
	bs.Buffer.SetLines(state.lines)
	bs.CursorX = state.cursorX
	bs.CursorY = state.cursorY
	bs.Buffer.SetModified(state.modified)

	// Invalidate highlighter cache
	if bs.Highlighter != nil {
		bs.Highlighter.InvalidateAll()
	}

	e.SetStatus("Undo", false)
}

// Redo reapplies an undone change
func (e *Editor) Redo() {
	bs := e.CurrentBuffer()
	if bs == nil || len(bs.RedoStack) == 0 {
		e.SetStatus("Already at newest change", true)
		return
	}

	// Save current state to undo stack
	currentState := UndoState{
		lines:    bs.Buffer.GetLines(),
		cursorX:  bs.CursorX,
		cursorY:  bs.CursorY,
		modified: bs.Buffer.IsModified(),
	}
	bs.UndoStack = append(bs.UndoStack, currentState)

	// Pop from redo stack
	state := bs.RedoStack[len(bs.RedoStack)-1]
	bs.RedoStack = bs.RedoStack[:len(bs.RedoStack)-1]

	// Restore state
	bs.Buffer.SetLines(state.lines)
	bs.CursorX = state.cursorX
	bs.CursorY = state.cursorY
	bs.Buffer.SetModified(state.modified)

	// Invalidate highlighter cache
	if bs.Highlighter != nil {
		bs.Highlighter.InvalidateAll()
	}

	e.SetStatus("Redo", false)
}

// YankToRegister yanks text to a register
func (e *Editor) YankToRegister(reg rune, content string, linewise bool) {
	e.registers[reg] = &Register{
		content:  content,
		linewise: linewise,
	}
	// Also copy to unnamed register
	e.registers['"'] = &Register{
		content:  content,
		linewise: linewise,
	}
}

// GetRegister returns the content of a register
func (e *Editor) GetRegister(reg rune) *Register {
	if r, ok := e.registers[reg]; ok {
		return r
	}
	return nil
}

// YankLine yanks the current line
func (e *Editor) YankLine() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	line := bs.Buffer.GetLine(bs.CursorY)
	e.YankToRegister('"', line, true)
	e.SetStatus("1 line yanked", false)
}

// YankSelection yanks the visual selection
func (e *Editor) YankSelection() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	startY, endY := bs.VisualStart.Y, bs.CursorY
	startX, endX := bs.VisualStart.X, bs.CursorX

	if startY > endY || (startY == endY && startX > endX) {
		startY, endY = endY, startY
		startX, endX = endX, startX
	}

	if e.mode == ModeVisualLine {
		// Yank entire lines
		var lines []string
		for y := startY; y <= endY; y++ {
			lines = append(lines, bs.Buffer.GetLine(y))
		}
		e.YankToRegister('"', strings.Join(lines, "\n"), true)
		e.SetStatus(fmt.Sprintf("%d lines yanked", len(lines)), false)
	} else {
		// Character-wise yank
		if startY == endY {
			line := bs.Buffer.GetLine(startY)
			runes := []rune(line)
			if endX >= len(runes) {
				endX = len(runes) - 1
			}
			if startX <= endX {
				e.YankToRegister('"', string(runes[startX:endX+1]), false)
			}
		} else {
			var content strings.Builder
			for y := startY; y <= endY; y++ {
				line := bs.Buffer.GetLine(y)
				runes := []rune(line)
				if y == startY {
					content.WriteString(string(runes[startX:]))
					content.WriteRune('\n')
				} else if y == endY {
					if endX < len(runes) {
						content.WriteString(string(runes[:endX+1]))
					} else {
						content.WriteString(line)
					}
				} else {
					content.WriteString(line)
					content.WriteRune('\n')
				}
			}
			e.YankToRegister('"', content.String(), false)
		}
		e.SetStatus("Selection yanked", false)
	}
}

// Put pastes from the unnamed register
func (e *Editor) Put(after bool) {
	e.PutFromRegister('"', after)
}

// PutFromRegister pastes from a specific register
func (e *Editor) PutFromRegister(reg rune, after bool) {
	r := e.GetRegister(reg)
	if r == nil || r.content == "" {
		e.SetStatus("Nothing to paste", true)
		return
	}

	e.SaveUndo()

	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	if r.linewise {
		// Paste as new lines
		lines := strings.Split(r.content, "\n")
		insertY := bs.CursorY
		if after {
			insertY++
		}

		for i, line := range lines {
			bs.Buffer.InsertLine(insertY+i, line)
		}

		if after {
			bs.CursorY++
		}
		bs.CursorX = 0

		// Invalidate highlighter
		if bs.Highlighter != nil {
			bs.Highlighter.InvalidateCache(insertY)
		}
	} else {
		// Paste inline
		line := bs.Buffer.GetLine(bs.CursorY)
		runes := []rune(line)
		insertX := bs.CursorX
		if after && len(runes) > 0 {
			insertX++
		}

		if insertX > len(runes) {
			insertX = len(runes)
		}

		newLine := string(runes[:insertX]) + r.content + string(runes[insertX:])
		bs.Buffer.SetLine(bs.CursorY, newLine)

		if after {
			bs.CursorX = insertX + len([]rune(r.content)) - 1
		} else {
			bs.CursorX = insertX + len([]rune(r.content)) - 1
		}

		// Invalidate highlighter
		if bs.Highlighter != nil {
			bs.Highlighter.InvalidateCache(bs.CursorY)
		}
	}

	e.SetStatus("Pasted", false)
}

// DeleteLine deletes the current line
func (e *Editor) DeleteLine() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	e.SaveUndo()

	// Yank before deleting
	line := bs.Buffer.GetLine(bs.CursorY)
	e.YankToRegister('"', line, true)

	bs.Buffer.DeleteLine(bs.CursorY)

	// Adjust cursor
	if bs.CursorY >= bs.Buffer.LineCount() {
		bs.CursorY = bs.Buffer.LineCount() - 1
	}
	if bs.CursorY < 0 {
		bs.CursorY = 0
	}

	// Clamp cursor X
	lineLen := len([]rune(bs.Buffer.GetLine(bs.CursorY)))
	if bs.CursorX >= lineLen {
		bs.CursorX = lineLen - 1
	}
	if bs.CursorX < 0 {
		bs.CursorX = 0
	}

	// Invalidate highlighter
	if bs.Highlighter != nil {
		bs.Highlighter.InvalidateCache(bs.CursorY)
	}

	e.SetStatus("1 line deleted", false)
}

// Search performs a search
func (e *Editor) Search(pattern string, direction int) {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	e.searchState.Pattern = pattern
	e.searchState.Direction = direction
	e.searchState.Matches = nil
	e.searchState.Current = -1

	if pattern == "" {
		return
	}

	// Compile regex (escape special chars for literal search)
	re, err := regexp.Compile(regexp.QuoteMeta(pattern))
	if err != nil {
		e.SetStatus(fmt.Sprintf("Invalid pattern: %v", err), true)
		return
	}

	// Find all matches
	for y := 0; y < bs.Buffer.LineCount(); y++ {
		line := bs.Buffer.GetLine(y)
		matches := re.FindAllStringIndex(line, -1)
		for _, m := range matches {
			e.searchState.Matches = append(e.searchState.Matches, SearchMatch{
				Line:  y,
				Start: len([]rune(line[:m[0]])),
				End:   len([]rune(line[:m[1]])),
			})
		}
	}

	if len(e.searchState.Matches) == 0 {
		e.SetStatus(fmt.Sprintf("Pattern not found: %s", pattern), true)
		return
	}

	// Find next match from cursor
	e.SearchNext()
}

// SearchNext moves to the next search match
func (e *Editor) SearchNext() {
	if len(e.searchState.Matches) == 0 {
		e.SetStatus("No search pattern", true)
		return
	}

	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	// Find next match after cursor
	dir := e.searchState.Direction
	startIdx := e.searchState.Current

	for i := 0; i < len(e.searchState.Matches); i++ {
		var idx int
		if dir > 0 {
			idx = (startIdx + 1 + i) % len(e.searchState.Matches)
		} else {
			idx = (startIdx - 1 - i + len(e.searchState.Matches)) % len(e.searchState.Matches)
		}

		match := e.searchState.Matches[idx]

		// Check if this match is after/before cursor
		if dir > 0 {
			if match.Line > bs.CursorY || (match.Line == bs.CursorY && match.Start > bs.CursorX) {
				e.searchState.Current = idx
				bs.CursorY = match.Line
				bs.CursorX = match.Start
				e.SetStatus(fmt.Sprintf("Match %d of %d", idx+1, len(e.searchState.Matches)), false)
				return
			}
		} else {
			if match.Line < bs.CursorY || (match.Line == bs.CursorY && match.Start < bs.CursorX) {
				e.searchState.Current = idx
				bs.CursorY = match.Line
				bs.CursorX = match.Start
				e.SetStatus(fmt.Sprintf("Match %d of %d", idx+1, len(e.searchState.Matches)), false)
				return
			}
		}
	}

	// Wrap around
	var idx int
	if dir > 0 {
		idx = 0
	} else {
		idx = len(e.searchState.Matches) - 1
	}
	match := e.searchState.Matches[idx]
	e.searchState.Current = idx
	bs.CursorY = match.Line
	bs.CursorX = match.Start
	e.SetStatus(fmt.Sprintf("Search wrapped - Match %d of %d", idx+1, len(e.searchState.Matches)), false)
}

// SearchPrev moves to the previous search match
func (e *Editor) SearchPrev() {
	e.searchState.Direction = -e.searchState.Direction
	e.SearchNext()
	e.searchState.Direction = -e.searchState.Direction
}

// NextBuffer switches to the next buffer
func (e *Editor) NextBuffer() {
	if len(e.buffers) > 1 {
		e.alternateBuffer = e.currentBuffer
		e.currentBuffer = (e.currentBuffer + 1) % len(e.buffers)
		e.SetStatus(fmt.Sprintf("Buffer %d of %d", e.currentBuffer+1, len(e.buffers)), false)
	}
}

// PrevBuffer switches to the previous buffer
func (e *Editor) PrevBuffer() {
	if len(e.buffers) > 1 {
		e.alternateBuffer = e.currentBuffer
		e.currentBuffer--
		if e.currentBuffer < 0 {
			e.currentBuffer = len(e.buffers) - 1
		}
		e.SetStatus(fmt.Sprintf("Buffer %d of %d", e.currentBuffer+1, len(e.buffers)), false)
	}
}

// AlternateBuffer switches to the alternate buffer (Ctrl+^)
func (e *Editor) AlternateBuffer() {
	if e.alternateBuffer >= 0 && e.alternateBuffer < len(e.buffers) && e.alternateBuffer != e.currentBuffer {
		oldCurrent := e.currentBuffer
		e.currentBuffer = e.alternateBuffer
		e.alternateBuffer = oldCurrent
		e.SetStatus(fmt.Sprintf("Buffer %d of %d", e.currentBuffer+1, len(e.buffers)), false)
	} else {
		e.SetStatus("No alternate buffer", true)
	}
}

// SwitchToBuffer switches to a specific buffer by index
func (e *Editor) SwitchToBuffer(index int) {
	if index >= 0 && index < len(e.buffers) && index != e.currentBuffer {
		e.alternateBuffer = e.currentBuffer
		e.currentBuffer = index
	}
}

// CloseCurrentBuffer closes the current buffer
func (e *Editor) CloseCurrentBuffer() bool {
	bs := e.CurrentBuffer()
	if bs == nil {
		return false
	}

	if bs.Buffer.IsModified() {
		e.SetStatus("Buffer has unsaved changes. Use :q! to force quit.", true)
		return false
	}

	if len(e.buffers) == 1 {
		// Last buffer - quit editor
		e.Quit()
		return true
	}

	// Remove buffer
	e.buffers = append(e.buffers[:e.currentBuffer], e.buffers[e.currentBuffer+1:]...)
	if e.currentBuffer >= len(e.buffers) {
		e.currentBuffer = len(e.buffers) - 1
	}

	return true
}

// Save saves the current buffer
func (e *Editor) Save() error {
	bs := e.CurrentBuffer()
	if bs == nil {
		return fmt.Errorf("no buffer")
	}

	if bs.Buffer.GetFilename() == "" {
		return fmt.Errorf("no filename")
	}

	err := bs.Buffer.SaveToFile("")
	if err != nil {
		e.SetStatus(fmt.Sprintf("Error saving: %v", err), true)
		return err
	}

	e.SetStatus(fmt.Sprintf("Written: %s", bs.Buffer.GetFilename()), false)
	return nil
}

// SaveAs saves the current buffer with a new filename
func (e *Editor) SaveAs(filename string) error {
	bs := e.CurrentBuffer()
	if bs == nil {
		return fmt.Errorf("no buffer")
	}

	err := bs.Buffer.SaveToFile(filename)
	if err != nil {
		e.SetStatus(fmt.Sprintf("Error saving: %v", err), true)
		return err
	}

	// Update highlighter for new file type
	lang := highlight.DetectLanguage(filename)
	scheme := highlight.GetScheme(e.config.ColorScheme)
	bs.Highlighter = highlight.NewHighlighter(lang, scheme)
	bs.Highlighter.InvalidateAll()

	e.SetStatus(fmt.Sprintf("Written: %s", filename), false)
	return nil
}

// GetConfig returns the editor configuration
func (e *Editor) GetConfig() *Config {
	return &e.config
}

// BufferCount returns the number of open buffers
func (e *Editor) BufferCount() int {
	return len(e.buffers)
}

// GetBufferState returns a buffer state by index
func (e *Editor) GetBufferState(index int) *BufferState {
	if index >= 0 && index < len(e.buffers) {
		return e.buffers[index]
	}
	return nil
}

// CurrentBufferIndex returns the index of the current buffer
func (e *Editor) CurrentBufferIndex() int {
	return e.currentBuffer
}

// GetStatusMessage returns the current status message
func (e *Editor) GetStatusMessage() (string, bool) {
	return e.statusMessage, e.statusError
}

// GetCommandBuffer returns the current command buffer
func (e *Editor) GetCommandBuffer() string {
	return e.commandBuffer
}

// SetCommandBuffer sets the command buffer
func (e *Editor) SetCommandBuffer(cmd string) {
	e.commandBuffer = cmd
}

// GetSearchState returns the search state
func (e *Editor) GetSearchState() *SearchState {
	return &e.searchState
}

// UpdateSize updates the editor's screen size
func (e *Editor) UpdateSize(width, height int) {
	e.width = width
	e.height = height
}

// GetSize returns the current screen dimensions
func (e *Editor) GetSize() (int, int) {
	return e.width, e.height
}

// GetScreen returns the tcell screen
func (e *Editor) GetScreen() tcell.Screen {
	return e.screen
}

// WordForward moves cursor to start of next word
func (e *Editor) WordForward() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	line := []rune(bs.Buffer.GetLine(bs.CursorY))

	// Skip current word
	for bs.CursorX < len(line) && !unicode.IsSpace(line[bs.CursorX]) {
		bs.CursorX++
	}

	// Skip whitespace
	for bs.CursorX < len(line) && unicode.IsSpace(line[bs.CursorX]) {
		bs.CursorX++
	}

	// If at end of line, move to next line
	if bs.CursorX >= len(line) && bs.CursorY < bs.Buffer.LineCount()-1 {
		bs.CursorY++
		bs.CursorX = 0
		line = []rune(bs.Buffer.GetLine(bs.CursorY))
		// Skip leading whitespace
		for bs.CursorX < len(line) && unicode.IsSpace(line[bs.CursorX]) {
			bs.CursorX++
		}
	}
}

// WordBackward moves cursor to start of previous word
func (e *Editor) WordBackward() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	line := []rune(bs.Buffer.GetLine(bs.CursorY))

	// If at start of line, go to previous line
	if bs.CursorX == 0 && bs.CursorY > 0 {
		bs.CursorY--
		line = []rune(bs.Buffer.GetLine(bs.CursorY))
		bs.CursorX = len(line)
	}

	// Skip whitespace backwards
	for bs.CursorX > 0 && unicode.IsSpace(line[bs.CursorX-1]) {
		bs.CursorX--
	}

	// Skip word backwards
	for bs.CursorX > 0 && !unicode.IsSpace(line[bs.CursorX-1]) {
		bs.CursorX--
	}
}

// EndOfWord moves cursor to end of current/next word
func (e *Editor) EndOfWord() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	line := []rune(bs.Buffer.GetLine(bs.CursorY))

	// Move forward one to start search
	if bs.CursorX < len(line)-1 {
		bs.CursorX++
	}

	// Skip whitespace
	for bs.CursorX < len(line) && unicode.IsSpace(line[bs.CursorX]) {
		bs.CursorX++
	}

	// Move to end of word
	for bs.CursorX < len(line)-1 && !unicode.IsSpace(line[bs.CursorX+1]) {
		bs.CursorX++
	}
}
