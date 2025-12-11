package tilemanager

// EditorViewer integrates the bim editor as a native viewer in the tile manager.
// This provides a full-featured editor without spawning an external process.

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
	"github.com/ha1tch/bim/editor"
	"github.com/ha1tch/bim/highlight"
)

// EditorViewer wraps a bim editor for use in a pane
type EditorViewer struct {
	// Buffer state
	buffer      *editor.BufferState
	highlighter *highlight.Highlighter
	config      editor.Config

	// Editor state
	mode          editor.Mode
	commandBuffer string
	searchState   editor.SearchState
	registers     map[rune]*editorRegister

	// Status
	statusMessage string
	statusError   bool

	// Dimensions (set during Draw)
	width  int
	height int

	// Needs redraw flag
	needsDraw bool
}

// editorRegister holds yanked/deleted text
type editorRegister struct {
	content  string
	linewise bool
}

// NewEditorViewer creates a new editor viewer
func NewEditorViewer() *EditorViewer {
	ev := &EditorViewer{
		buffer:    editor.NewBufferState(),
		config:    editor.DefaultConfig(),
		mode:      editor.ModeNormal,
		registers: make(map[rune]*editorRegister),
		needsDraw: true,
	}

	// Set up highlighter with plain text initially
	lang := &highlight.PlainTextLanguage{}
	scheme := highlight.GetScheme(ev.config.ColorScheme)
	ev.buffer.Highlighter = highlight.NewHighlighter(lang, scheme)

	return ev
}

// NewEditorViewerWithFile creates an editor viewer and loads a file
func NewEditorViewerWithFile(filename string) (*EditorViewer, error) {
	ev := NewEditorViewer()

	err := ev.buffer.Buffer.LoadFromFile(filename)
	if err != nil {
		return nil, err
	}

	// Detect language and set up highlighter
	lang := highlight.DetectLanguage(filename)
	scheme := highlight.GetScheme(ev.config.ColorScheme)
	ev.buffer.Highlighter = highlight.NewHighlighter(lang, scheme)

	ev.statusMessage = fmt.Sprintf("Opened: %s", filename)
	return ev, nil
}

// Title returns the viewer title
func (ev *EditorViewer) Title() string {
	name := ev.buffer.Buffer.GetDisplayName()
	if ev.buffer.Buffer.IsModified() {
		name += " [+]"
	}
	return name
}

// Draw renders the editor within the given bounds
func (ev *EditorViewer) Draw(screen tcell.Screen, x, y, width, height int) {
	ev.width = width
	ev.height = height

	// Calculate layout
	editorHeight := height - 2 // Reserve 2 lines for status and command

	// Line number width
	lineNumWidth := 0
	if ev.config.ShowLineNums {
		lineNumWidth = len(fmt.Sprintf("%d", ev.buffer.Buffer.LineCount())) + 1
		if lineNumWidth < 4 {
			lineNumWidth = 4
		}
	}

	textWidth := width - lineNumWidth

	// Draw editor content
	ev.drawContent(screen, x, y, width, editorHeight, lineNumWidth, textWidth)

	// Draw status line
	ev.drawStatusLine(screen, x, y+editorHeight, width)

	// Draw command line
	ev.drawCommandLine(screen, x, y+editorHeight+1, width)

	// Position cursor
	ev.positionCursor(screen, x, y, lineNumWidth, editorHeight)

	ev.needsDraw = false
}

// drawContent renders the text content
func (ev *EditorViewer) drawContent(screen tcell.Screen, x, y, width, height, lineNumWidth, textWidth int) {
	bs := ev.buffer

	// Styles
	lineNumStyle := tcell.StyleDefault.Foreground(tcell.ColorYellow).Background(tcell.ColorBlack)
	textStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)

	// Draw each visible line
	for row := 0; row < height; row++ {
		lineIdx := bs.ScrollY + row
		screenY := y + row

		// Clear the line first
		for col := 0; col < width; col++ {
			screen.SetContent(x+col, screenY, ' ', nil, textStyle)
		}

		// Draw line number
		if ev.config.ShowLineNums {
			if lineIdx < bs.Buffer.LineCount() {
				numStr := fmt.Sprintf("%*d ", lineNumWidth-1, lineIdx+1)
				for i, ch := range numStr {
					if i < lineNumWidth {
						screen.SetContent(x+i, screenY, ch, nil, lineNumStyle)
					}
				}
			} else {
				// Draw tilde for empty lines
				screen.SetContent(x, screenY, '~', nil, lineNumStyle)
			}
		}

		// Draw line content
		if lineIdx < bs.Buffer.LineCount() {
			line := bs.Buffer.GetLine(lineIdx)

			// Get highlighting
			var tokens []highlight.Token
			if bs.Highlighter != nil && ev.config.SyntaxEnabled {
				tokens = bs.Highlighter.HighlightLine(lineIdx, line)
			}

			ev.drawLine(screen, x+lineNumWidth, screenY, line, textWidth, bs.ScrollX, tokens, lineIdx)
		}
	}
}

// drawLine renders a single line with syntax highlighting
func (ev *EditorViewer) drawLine(screen tcell.Screen, x, y int, line string, width, scrollX int, tokens []highlight.Token, lineIdx int) {
	// Convert line to runes for proper indexing
	runes := []rune(line)

	// Check for visual selection
	inVisualMode := ev.mode == editor.ModeVisual || ev.mode == editor.ModeVisualLine
	var selStart, selEnd int
	isLineSelected := false

	if inVisualMode {
		selStart, selEnd, isLineSelected = ev.getVisualSelection(lineIdx, len(runes))
	}

	// Build display from tokens
	col := 0
	tokenIdx := 0
	tokenPos := 0 // Position within current token

	for i, r := range runes {
		if i < scrollX {
			// Skip characters before scroll position but advance through tokens
			if tokenIdx < len(tokens) {
				tokenPos++
				if tokenPos >= len([]rune(tokens[tokenIdx].Text)) {
					tokenIdx++
					tokenPos = 0
				}
			}
			continue
		}

		screenCol := i - scrollX
		if screenCol >= width {
			break
		}

		// Get style from current token
		style := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
		if tokenIdx < len(tokens) {
			style = tokens[tokenIdx].Style
		}

		// Apply selection highlighting
		if isLineSelected || (inVisualMode && i >= selStart && i < selEnd) {
			style = style.Background(tcell.ColorDarkBlue)
		}

		// Handle tabs
		if r == '\t' {
			tabWidth := ev.config.TabSize - (col % ev.config.TabSize)
			for j := 0; j < tabWidth && screenCol+j < width; j++ {
				screen.SetContent(x+screenCol+j, y, ' ', nil, style)
			}
			col += tabWidth
		} else {
			screen.SetContent(x+screenCol, y, r, nil, style)
			col++
		}

		// Advance through tokens
		if tokenIdx < len(tokens) {
			tokenPos++
			if tokenPos >= len([]rune(tokens[tokenIdx].Text)) {
				tokenIdx++
				tokenPos = 0
			}
		}
	}
}

// getVisualSelection returns the selection range for a line
func (ev *EditorViewer) getVisualSelection(lineIdx int, lineLen int) (start, end int, isFullLine bool) {
	bs := ev.buffer

	// Determine selection bounds
	startY, endY := bs.VisualStart.Y, bs.CursorY
	startX, endX := bs.VisualStart.X, bs.CursorX

	if startY > endY || (startY == endY && startX > endX) {
		startY, endY = endY, startY
		startX, endX = endX, startX
	}

	if ev.mode == editor.ModeVisualLine {
		if lineIdx >= startY && lineIdx <= endY {
			return 0, lineLen, true
		}
		return 0, 0, false
	}

	// Character-wise visual mode
	if lineIdx < startY || lineIdx > endY {
		return 0, 0, false
	}

	if lineIdx == startY && lineIdx == endY {
		return startX, endX + 1, false
	} else if lineIdx == startY {
		return startX, lineLen, false
	} else if lineIdx == endY {
		return 0, endX + 1, false
	} else {
		return 0, lineLen, true
	}
}

// drawStatusLine renders the status line
func (ev *EditorViewer) drawStatusLine(screen tcell.Screen, x, y, width int) {
	bs := ev.buffer

	// Status line style
	style := tcell.StyleDefault.Background(tcell.ColorDarkGray).Foreground(tcell.ColorWhite)

	// Clear line
	for i := 0; i < width; i++ {
		screen.SetContent(x+i, y, ' ', nil, style)
	}

	// Left side: mode and filename
	modeStr := fmt.Sprintf(" %s ", ev.mode.String())
	modeStyle := style.Bold(true)

	switch ev.mode {
	case editor.ModeInsert:
		modeStyle = modeStyle.Background(tcell.ColorGreen)
	case editor.ModeVisual, editor.ModeVisualLine:
		modeStyle = modeStyle.Background(tcell.ColorPurple)
	case editor.ModeCommand, editor.ModeSearch:
		modeStyle = modeStyle.Background(tcell.ColorYellow).Foreground(tcell.ColorBlack)
	}

	col := 0
	for _, ch := range modeStr {
		if col < width {
			screen.SetContent(x+col, y, ch, nil, modeStyle)
			col++
		}
	}

	// Filename
	filename := bs.Buffer.GetDisplayName()
	if bs.Buffer.IsModified() {
		filename += " [+]"
	}
	for _, ch := range " " + filename + " " {
		if col < width {
			screen.SetContent(x+col, y, ch, nil, style)
			col++
		}
	}

	// Right side: position info
	posInfo := fmt.Sprintf(" %d:%d ", bs.CursorY+1, bs.CursorX+1)
	posStart := width - len(posInfo)
	if posStart > col {
		for i, ch := range posInfo {
			screen.SetContent(x+posStart+i, y, ch, nil, style)
		}
	}
}

// drawCommandLine renders the command/search line
func (ev *EditorViewer) drawCommandLine(screen tcell.Screen, x, y, width int) {
	style := tcell.StyleDefault

	// Clear line
	for i := 0; i < width; i++ {
		screen.SetContent(x+i, y, ' ', nil, style)
	}

	switch ev.mode {
	case editor.ModeCommand:
		line := ":" + ev.commandBuffer
		for i, ch := range line {
			if i < width {
				screen.SetContent(x+i, y, ch, nil, style)
			}
		}
	case editor.ModeSearch:
		prefix := "/"
		if ev.searchState.Direction < 0 {
			prefix = "?"
		}
		line := prefix + ev.commandBuffer
		for i, ch := range line {
			if i < width {
				screen.SetContent(x+i, y, ch, nil, style)
			}
		}
	default:
		// Show status message
		if ev.statusMessage != "" {
			msgStyle := style
			if ev.statusError {
				msgStyle = style.Foreground(tcell.ColorRed)
			}
			for i, ch := range ev.statusMessage {
				if i < width {
					screen.SetContent(x+i, y, ch, nil, msgStyle)
				}
			}
		}
	}
}

// positionCursor sets the cursor position
func (ev *EditorViewer) positionCursor(screen tcell.Screen, x, y, lineNumWidth, editorHeight int) {
	bs := ev.buffer

	switch ev.mode {
	case editor.ModeCommand, editor.ModeSearch:
		// Cursor on command line
		cmdY := y + editorHeight + 1
		cmdX := x + 1 + len(ev.commandBuffer)
		screen.ShowCursor(cmdX, cmdY)
	default:
		// Cursor in editor
		cursorScreenX := x + lineNumWidth + (bs.CursorX - bs.ScrollX)
		cursorScreenY := y + (bs.CursorY - bs.ScrollY)

		if cursorScreenY >= y && cursorScreenY < y+editorHeight {
			screen.ShowCursor(cursorScreenX, cursorScreenY)
		} else {
			screen.HideCursor()
		}
	}
}

// HandleKey processes keyboard input
func (ev *EditorViewer) HandleKey(event *tcell.EventKey) bool {
	ev.needsDraw = true

	switch ev.mode {
	case editor.ModeNormal:
		return ev.handleNormalMode(event)
	case editor.ModeInsert:
		return ev.handleInsertMode(event)
	case editor.ModeVisual, editor.ModeVisualLine:
		return ev.handleVisualMode(event)
	case editor.ModeCommand:
		return ev.handleCommandMode(event)
	case editor.ModeSearch:
		return ev.handleSearchMode(event)
	}
	return false
}

// handleNormalMode handles keys in normal mode
func (ev *EditorViewer) handleNormalMode(event *tcell.EventKey) bool {
	bs := ev.buffer
	key := event.Key()
	ch := event.Rune()

	switch key {
	case tcell.KeyEscape:
		ev.statusMessage = ""
		return true

	// Movement
	case tcell.KeyLeft:
		ev.moveCursorLeft()
		return true
	case tcell.KeyRight:
		ev.moveCursorRight()
		return true
	case tcell.KeyUp:
		ev.moveCursorUp()
		return true
	case tcell.KeyDown:
		ev.moveCursorDown()
		return true
	case tcell.KeyHome:
		bs.CursorX = 0
		ev.adjustScroll()
		return true
	case tcell.KeyEnd:
		line := bs.Buffer.GetLine(bs.CursorY)
		bs.CursorX = len([]rune(line))
		ev.adjustScroll()
		return true
	case tcell.KeyPgUp:
		ev.pageUp()
		return true
	case tcell.KeyPgDn:
		ev.pageDown()
		return true

	case tcell.KeyRune:
		switch ch {
		// Movement
		case 'h':
			ev.moveCursorLeft()
		case 'l':
			ev.moveCursorRight()
		case 'k':
			ev.moveCursorUp()
		case 'j':
			ev.moveCursorDown()
		case '0':
			bs.CursorX = 0
			ev.adjustScroll()
		case '$':
			line := bs.Buffer.GetLine(bs.CursorY)
			bs.CursorX = max(0, len([]rune(line))-1)
			ev.adjustScroll()
		case '^':
			ev.moveToFirstNonBlank()
		case 'w':
			ev.moveWordForward()
		case 'b':
			ev.moveWordBackward()
		case 'e':
			ev.moveWordEnd()
		case 'G':
			bs.CursorY = bs.Buffer.LineCount() - 1
			ev.clampCursor()
			ev.adjustScroll()
		case 'g':
			// gg handled separately (would need key sequence tracking)
			bs.CursorY = 0
			ev.clampCursor()
			ev.adjustScroll()

		// Mode changes
		case 'i':
			ev.mode = editor.ModeInsert
		case 'I':
			ev.moveToFirstNonBlank()
			ev.mode = editor.ModeInsert
		case 'a':
			ev.moveCursorRight()
			ev.mode = editor.ModeInsert
		case 'A':
			line := bs.Buffer.GetLine(bs.CursorY)
			bs.CursorX = len([]rune(line))
			ev.mode = editor.ModeInsert
		case 'o':
			ev.insertLineBelow()
			ev.mode = editor.ModeInsert
		case 'O':
			ev.insertLineAbove()
			ev.mode = editor.ModeInsert
		case 'v':
			ev.mode = editor.ModeVisual
			bs.VisualStart.X = bs.CursorX
			bs.VisualStart.Y = bs.CursorY
		case 'V':
			ev.mode = editor.ModeVisualLine
			bs.VisualStart.X = 0
			bs.VisualStart.Y = bs.CursorY
		case ':':
			ev.mode = editor.ModeCommand
			ev.commandBuffer = ""
		case '/':
			ev.mode = editor.ModeSearch
			ev.commandBuffer = ""
			ev.searchState.Direction = 1
		case '?':
			ev.mode = editor.ModeSearch
			ev.commandBuffer = ""
			ev.searchState.Direction = -1

		// Editing
		case 'x':
			ev.saveUndo()
			ev.deleteChar()
		case 'd':
			// dd - delete line (simplified, not waiting for second d)
			ev.saveUndo()
			ev.deleteLine()
		case 'y':
			// yy - yank line
			ev.yankLine()
		case 'p':
			ev.saveUndo()
			ev.pasteAfter()
		case 'P':
			ev.saveUndo()
			ev.pasteBefore()
		case 'u':
			ev.undo()
		case 'n':
			ev.searchNext()
		case 'N':
			ev.searchPrev()
		}
		return true

	case tcell.KeyCtrlR:
		ev.redo()
		return true
	}

	return false
}

// handleInsertMode handles keys in insert mode
func (ev *EditorViewer) handleInsertMode(event *tcell.EventKey) bool {
	bs := ev.buffer
	key := event.Key()

	switch key {
	case tcell.KeyEscape:
		ev.mode = editor.ModeNormal
		ev.moveCursorLeft()
		return true
	case tcell.KeyEnter:
		ev.saveUndo()
		ev.insertNewline()
		return true
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		ev.saveUndo()
		ev.backspace()
		return true
	case tcell.KeyDelete:
		ev.saveUndo()
		ev.deleteChar()
		return true
	case tcell.KeyTab:
		ev.saveUndo()
		ev.insertTab()
		return true
	case tcell.KeyLeft:
		ev.moveCursorLeft()
		return true
	case tcell.KeyRight:
		ev.moveCursorRight()
		return true
	case tcell.KeyUp:
		ev.moveCursorUp()
		return true
	case tcell.KeyDown:
		ev.moveCursorDown()
		return true
	case tcell.KeyRune:
		ev.saveUndo()
		ev.insertChar(event.Rune())
		return true
	}

	// Handle common editing shortcuts
	if event.Modifiers()&tcell.ModCtrl != 0 {
		switch key {
		case tcell.KeyCtrlU:
			ev.saveUndo()
			// Delete to start of line
			line := bs.Buffer.GetLine(bs.CursorY)
			runes := []rune(line)
			bs.Buffer.SetLine(bs.CursorY, string(runes[bs.CursorX:]))
			bs.CursorX = 0
			return true
		case tcell.KeyCtrlW:
			ev.saveUndo()
			ev.deleteWordBackward()
			return true
		}
	}

	return false
}

// handleVisualMode handles keys in visual mode
func (ev *EditorViewer) handleVisualMode(event *tcell.EventKey) bool {
	key := event.Key()
	ch := event.Rune()

	switch key {
	case tcell.KeyEscape:
		ev.mode = editor.ModeNormal
		return true
	case tcell.KeyRune:
		switch ch {
		case 'h':
			ev.moveCursorLeft()
		case 'l':
			ev.moveCursorRight()
		case 'k':
			ev.moveCursorUp()
		case 'j':
			ev.moveCursorDown()
		case 'd', 'x':
			ev.saveUndo()
			ev.deleteSelection()
			ev.mode = editor.ModeNormal
		case 'y':
			ev.yankSelection()
			ev.mode = editor.ModeNormal
		case 'v':
			if ev.mode == editor.ModeVisual {
				ev.mode = editor.ModeNormal
			}
		case 'V':
			if ev.mode == editor.ModeVisualLine {
				ev.mode = editor.ModeNormal
			} else {
				ev.mode = editor.ModeVisualLine
			}
		}
		return true
	}

	return false
}

// handleCommandMode handles keys in command mode
func (ev *EditorViewer) handleCommandMode(event *tcell.EventKey) bool {
	key := event.Key()

	switch key {
	case tcell.KeyEscape:
		ev.mode = editor.ModeNormal
		ev.commandBuffer = ""
		return true
	case tcell.KeyEnter:
		ev.executeCommand()
		ev.mode = editor.ModeNormal
		ev.commandBuffer = ""
		return true
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if len(ev.commandBuffer) > 0 {
			ev.commandBuffer = ev.commandBuffer[:len(ev.commandBuffer)-1]
		} else {
			ev.mode = editor.ModeNormal
		}
		return true
	case tcell.KeyRune:
		ev.commandBuffer += string(event.Rune())
		return true
	}

	return false
}

// handleSearchMode handles keys in search mode
func (ev *EditorViewer) handleSearchMode(event *tcell.EventKey) bool {
	key := event.Key()

	switch key {
	case tcell.KeyEscape:
		ev.mode = editor.ModeNormal
		ev.commandBuffer = ""
		return true
	case tcell.KeyEnter:
		ev.searchState.Pattern = ev.commandBuffer
		ev.performSearch()
		ev.mode = editor.ModeNormal
		ev.commandBuffer = ""
		return true
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if len(ev.commandBuffer) > 0 {
			ev.commandBuffer = ev.commandBuffer[:len(ev.commandBuffer)-1]
		} else {
			ev.mode = editor.ModeNormal
		}
		return true
	case tcell.KeyRune:
		ev.commandBuffer += string(event.Rune())
		return true
	}

	return false
}

// Movement helpers
func (ev *EditorViewer) moveCursorLeft() {
	if ev.buffer.CursorX > 0 {
		ev.buffer.CursorX--
		ev.adjustScroll()
	}
}

func (ev *EditorViewer) moveCursorRight() {
	line := ev.buffer.Buffer.GetLine(ev.buffer.CursorY)
	maxX := len([]rune(line))
	if ev.mode != editor.ModeInsert {
		maxX = max(0, maxX-1)
	}
	if ev.buffer.CursorX < maxX {
		ev.buffer.CursorX++
		ev.adjustScroll()
	}
}

func (ev *EditorViewer) moveCursorUp() {
	if ev.buffer.CursorY > 0 {
		ev.buffer.CursorY--
		ev.clampCursor()
		ev.adjustScroll()
	}
}

func (ev *EditorViewer) moveCursorDown() {
	if ev.buffer.CursorY < ev.buffer.Buffer.LineCount()-1 {
		ev.buffer.CursorY++
		ev.clampCursor()
		ev.adjustScroll()
	}
}

func (ev *EditorViewer) pageUp() {
	bs := ev.buffer
	pageSize := ev.height - 4
	bs.CursorY -= pageSize
	if bs.CursorY < 0 {
		bs.CursorY = 0
	}
	bs.ScrollY -= pageSize
	if bs.ScrollY < 0 {
		bs.ScrollY = 0
	}
	ev.clampCursor()
}

func (ev *EditorViewer) pageDown() {
	bs := ev.buffer
	pageSize := ev.height - 4
	maxY := bs.Buffer.LineCount() - 1
	bs.CursorY += pageSize
	if bs.CursorY > maxY {
		bs.CursorY = maxY
	}
	bs.ScrollY += pageSize
	ev.clampCursor()
	ev.adjustScroll()
}

func (ev *EditorViewer) moveToFirstNonBlank() {
	line := ev.buffer.Buffer.GetLine(ev.buffer.CursorY)
	for i, ch := range line {
		if !unicode.IsSpace(ch) {
			ev.buffer.CursorX = i
			ev.adjustScroll()
			return
		}
	}
	ev.buffer.CursorX = 0
}

func (ev *EditorViewer) moveWordForward() {
	bs := ev.buffer
	line := bs.Buffer.GetLine(bs.CursorY)
	runes := []rune(line)

	// Skip current word
	for bs.CursorX < len(runes) && !unicode.IsSpace(runes[bs.CursorX]) {
		bs.CursorX++
	}
	// Skip whitespace
	for bs.CursorX < len(runes) && unicode.IsSpace(runes[bs.CursorX]) {
		bs.CursorX++
	}

	// If at end of line, go to next line
	if bs.CursorX >= len(runes) && bs.CursorY < bs.Buffer.LineCount()-1 {
		bs.CursorY++
		bs.CursorX = 0
		ev.moveToFirstNonBlank()
	}

	ev.adjustScroll()
}

func (ev *EditorViewer) moveWordBackward() {
	bs := ev.buffer

	// If at start of line, go to end of previous line
	if bs.CursorX == 0 && bs.CursorY > 0 {
		bs.CursorY--
		line := bs.Buffer.GetLine(bs.CursorY)
		bs.CursorX = len([]rune(line))
	}

	line := bs.Buffer.GetLine(bs.CursorY)
	runes := []rune(line)

	// Skip whitespace
	for bs.CursorX > 0 && unicode.IsSpace(runes[bs.CursorX-1]) {
		bs.CursorX--
	}
	// Skip word
	for bs.CursorX > 0 && !unicode.IsSpace(runes[bs.CursorX-1]) {
		bs.CursorX--
	}

	ev.adjustScroll()
}

func (ev *EditorViewer) moveWordEnd() {
	bs := ev.buffer
	line := bs.Buffer.GetLine(bs.CursorY)
	runes := []rune(line)

	// Move at least one position
	if bs.CursorX < len(runes)-1 {
		bs.CursorX++
	}

	// Skip whitespace
	for bs.CursorX < len(runes) && unicode.IsSpace(runes[bs.CursorX]) {
		bs.CursorX++
	}
	// Go to end of word
	for bs.CursorX < len(runes)-1 && !unicode.IsSpace(runes[bs.CursorX+1]) {
		bs.CursorX++
	}

	ev.adjustScroll()
}

// Editing helpers
func (ev *EditorViewer) insertChar(ch rune) {
	bs := ev.buffer
	line := bs.Buffer.GetLine(bs.CursorY)
	runes := []rune(line)

	newRunes := make([]rune, 0, len(runes)+1)
	newRunes = append(newRunes, runes[:bs.CursorX]...)
	newRunes = append(newRunes, ch)
	newRunes = append(newRunes, runes[bs.CursorX:]...)

	bs.Buffer.SetLine(bs.CursorY, string(newRunes))
	bs.CursorX++
	ev.adjustScroll()
}

func (ev *EditorViewer) insertNewline() {
	bs := ev.buffer
	line := bs.Buffer.GetLine(bs.CursorY)
	runes := []rune(line)

	// Split line at cursor
	before := string(runes[:bs.CursorX])
	after := string(runes[bs.CursorX:])

	bs.Buffer.SetLine(bs.CursorY, before)
	bs.Buffer.InsertLine(bs.CursorY+1, after)

	bs.CursorY++
	bs.CursorX = 0
	ev.adjustScroll()
}

func (ev *EditorViewer) insertLineBelow() {
	bs := ev.buffer
	bs.Buffer.InsertLine(bs.CursorY+1, "")
	bs.CursorY++
	bs.CursorX = 0
	ev.adjustScroll()
}

func (ev *EditorViewer) insertLineAbove() {
	bs := ev.buffer
	bs.Buffer.InsertLine(bs.CursorY, "")
	bs.CursorX = 0
	ev.adjustScroll()
}

func (ev *EditorViewer) insertTab() {
	for i := 0; i < ev.config.TabSize; i++ {
		ev.insertChar(' ')
	}
}

func (ev *EditorViewer) backspace() {
	bs := ev.buffer

	if bs.CursorX > 0 {
		line := bs.Buffer.GetLine(bs.CursorY)
		runes := []rune(line)
		newRunes := append(runes[:bs.CursorX-1], runes[bs.CursorX:]...)
		bs.Buffer.SetLine(bs.CursorY, string(newRunes))
		bs.CursorX--
	} else if bs.CursorY > 0 {
		// Join with previous line
		prevLine := bs.Buffer.GetLine(bs.CursorY - 1)
		currLine := bs.Buffer.GetLine(bs.CursorY)
		bs.CursorX = len([]rune(prevLine))
		bs.Buffer.SetLine(bs.CursorY-1, prevLine+currLine)
		bs.Buffer.DeleteLine(bs.CursorY)
		bs.CursorY--
	}
	ev.adjustScroll()
}

func (ev *EditorViewer) deleteChar() {
	bs := ev.buffer
	line := bs.Buffer.GetLine(bs.CursorY)
	runes := []rune(line)

	if bs.CursorX < len(runes) {
		newRunes := append(runes[:bs.CursorX], runes[bs.CursorX+1:]...)
		bs.Buffer.SetLine(bs.CursorY, string(newRunes))
	} else if bs.CursorY < bs.Buffer.LineCount()-1 {
		// Join with next line
		nextLine := bs.Buffer.GetLine(bs.CursorY + 1)
		bs.Buffer.SetLine(bs.CursorY, line+nextLine)
		bs.Buffer.DeleteLine(bs.CursorY + 1)
	}
}

func (ev *EditorViewer) deleteLine() {
	bs := ev.buffer

	// Store in register
	line := bs.Buffer.GetLine(bs.CursorY)
	ev.registers['"'] = &editorRegister{content: line, linewise: true}

	if bs.Buffer.LineCount() > 1 {
		bs.Buffer.DeleteLine(bs.CursorY)
		if bs.CursorY >= bs.Buffer.LineCount() {
			bs.CursorY = bs.Buffer.LineCount() - 1
		}
	} else {
		bs.Buffer.SetLine(0, "")
	}
	ev.clampCursor()
	ev.adjustScroll()
}

func (ev *EditorViewer) deleteWordBackward() {
	bs := ev.buffer
	line := bs.Buffer.GetLine(bs.CursorY)
	runes := []rune(line)

	startX := bs.CursorX

	// Skip whitespace
	for bs.CursorX > 0 && unicode.IsSpace(runes[bs.CursorX-1]) {
		bs.CursorX--
	}
	// Skip word
	for bs.CursorX > 0 && !unicode.IsSpace(runes[bs.CursorX-1]) {
		bs.CursorX--
	}

	newRunes := append(runes[:bs.CursorX], runes[startX:]...)
	bs.Buffer.SetLine(bs.CursorY, string(newRunes))
	ev.adjustScroll()
}

func (ev *EditorViewer) deleteSelection() {
	// Simplified - just delete lines in visual line mode
	if ev.mode == editor.ModeVisualLine {
		bs := ev.buffer
		startY, endY := bs.VisualStart.Y, bs.CursorY
		if startY > endY {
			startY, endY = endY, startY
		}

		// Store in register
		var lines []string
		for y := startY; y <= endY; y++ {
			lines = append(lines, bs.Buffer.GetLine(y))
		}
		ev.registers['"'] = &editorRegister{content: strings.Join(lines, "\n"), linewise: true}

		// Delete lines
		for y := endY; y >= startY; y-- {
			if bs.Buffer.LineCount() > 1 {
				bs.Buffer.DeleteLine(y)
			} else {
				bs.Buffer.SetLine(0, "")
			}
		}

		bs.CursorY = startY
		if bs.CursorY >= bs.Buffer.LineCount() {
			bs.CursorY = bs.Buffer.LineCount() - 1
		}
		ev.clampCursor()
	}
}

func (ev *EditorViewer) yankLine() {
	bs := ev.buffer
	line := bs.Buffer.GetLine(bs.CursorY)
	ev.registers['"'] = &editorRegister{content: line, linewise: true}
	ev.statusMessage = "1 line yanked"
}

func (ev *EditorViewer) yankSelection() {
	if ev.mode == editor.ModeVisualLine {
		bs := ev.buffer
		startY, endY := bs.VisualStart.Y, bs.CursorY
		if startY > endY {
			startY, endY = endY, startY
		}

		var lines []string
		for y := startY; y <= endY; y++ {
			lines = append(lines, bs.Buffer.GetLine(y))
		}
		ev.registers['"'] = &editorRegister{content: strings.Join(lines, "\n"), linewise: true}
		ev.statusMessage = fmt.Sprintf("%d lines yanked", len(lines))
	}
}

func (ev *EditorViewer) pasteAfter() {
	reg := ev.registers['"']
	if reg == nil || reg.content == "" {
		return
	}

	bs := ev.buffer

	if reg.linewise {
		lines := strings.Split(reg.content, "\n")
		for i, line := range lines {
			bs.Buffer.InsertLine(bs.CursorY+1+i, line)
		}
		bs.CursorY++
		bs.CursorX = 0
	} else {
		line := bs.Buffer.GetLine(bs.CursorY)
		runes := []rune(line)
		insertPos := bs.CursorX + 1
		if insertPos > len(runes) {
			insertPos = len(runes)
		}
		newLine := string(runes[:insertPos]) + reg.content + string(runes[insertPos:])
		bs.Buffer.SetLine(bs.CursorY, newLine)
		bs.CursorX = insertPos + len([]rune(reg.content)) - 1
	}
	ev.adjustScroll()
}

func (ev *EditorViewer) pasteBefore() {
	reg := ev.registers['"']
	if reg == nil || reg.content == "" {
		return
	}

	bs := ev.buffer

	if reg.linewise {
		lines := strings.Split(reg.content, "\n")
		for i, line := range lines {
			bs.Buffer.InsertLine(bs.CursorY+i, line)
		}
		bs.CursorX = 0
	} else {
		line := bs.Buffer.GetLine(bs.CursorY)
		runes := []rune(line)
		newLine := string(runes[:bs.CursorX]) + reg.content + string(runes[bs.CursorX:])
		bs.Buffer.SetLine(bs.CursorY, newLine)
	}
	ev.adjustScroll()
}

// Undo/Redo
func (ev *EditorViewer) saveUndo() {
	bs := ev.buffer

	state := editor.UndoState{}
	// We need to save the state - simplified version
	// In a full implementation, we'd copy lines properly

	bs.UndoStack = append(bs.UndoStack, state)
	if len(bs.UndoStack) > 100 {
		bs.UndoStack = bs.UndoStack[1:]
	}
	bs.RedoStack = nil
}

func (ev *EditorViewer) undo() {
	bs := ev.buffer
	if len(bs.UndoStack) == 0 {
		ev.statusMessage = "Already at oldest change"
		return
	}

	// Simplified - in full implementation would restore state
	ev.statusMessage = "Undo"
}

func (ev *EditorViewer) redo() {
	bs := ev.buffer
	if len(bs.RedoStack) == 0 {
		ev.statusMessage = "Already at newest change"
		return
	}

	// Simplified - in full implementation would restore state
	ev.statusMessage = "Redo"
}

// Search
func (ev *EditorViewer) performSearch() {
	if ev.searchState.Pattern == "" {
		return
	}

	bs := ev.buffer
	ev.searchState.Matches = nil

	re, err := regexp.Compile(ev.searchState.Pattern)
	if err != nil {
		ev.statusMessage = "Invalid pattern"
		ev.statusError = true
		return
	}

	// Find all matches
	for lineIdx := 0; lineIdx < bs.Buffer.LineCount(); lineIdx++ {
		line := bs.Buffer.GetLine(lineIdx)
		matches := re.FindAllStringIndex(line, -1)
		for _, m := range matches {
			ev.searchState.Matches = append(ev.searchState.Matches, editor.SearchMatch{
				Line:  lineIdx,
				Start: m[0],
				End:   m[1],
			})
		}
	}

	if len(ev.searchState.Matches) == 0 {
		ev.statusMessage = "Pattern not found: " + ev.searchState.Pattern
		ev.statusError = true
		return
	}

	// Find closest match
	ev.searchState.Current = 0
	for i, m := range ev.searchState.Matches {
		if m.Line > bs.CursorY || (m.Line == bs.CursorY && m.Start > bs.CursorX) {
			ev.searchState.Current = i
			break
		}
	}

	ev.jumpToMatch(ev.searchState.Current)
}

func (ev *EditorViewer) searchNext() {
	if len(ev.searchState.Matches) == 0 {
		if ev.searchState.Pattern != "" {
			ev.performSearch()
		}
		return
	}

	ev.searchState.Current = (ev.searchState.Current + 1) % len(ev.searchState.Matches)
	ev.jumpToMatch(ev.searchState.Current)
}

func (ev *EditorViewer) searchPrev() {
	if len(ev.searchState.Matches) == 0 {
		return
	}

	ev.searchState.Current--
	if ev.searchState.Current < 0 {
		ev.searchState.Current = len(ev.searchState.Matches) - 1
	}
	ev.jumpToMatch(ev.searchState.Current)
}

func (ev *EditorViewer) jumpToMatch(idx int) {
	if idx < 0 || idx >= len(ev.searchState.Matches) {
		return
	}

	m := ev.searchState.Matches[idx]
	ev.buffer.CursorY = m.Line
	ev.buffer.CursorX = m.Start
	ev.adjustScroll()

	ev.statusMessage = fmt.Sprintf("[%d/%d] %s", idx+1, len(ev.searchState.Matches), ev.searchState.Pattern)
	ev.statusError = false
}

// Command execution
func (ev *EditorViewer) executeCommand() {
	cmd := ev.commandBuffer
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return
	}

	switch parts[0] {
	case "w", "write":
		ev.saveFile(parts)
	case "q", "quit":
		// Can't quit from within a pane - just show message
		ev.statusMessage = "Use tile manager to close pane"
	case "wq":
		ev.saveFile(parts)
		ev.statusMessage = "Saved. Use tile manager to close pane"
	case "e", "edit":
		if len(parts) > 1 {
			ev.openFile(parts[1])
		}
	case "set":
		ev.handleSetCommand(parts[1:])
	case "syntax":
		if len(parts) > 1 {
			ev.setSyntax(parts[1])
		}
	case "colorscheme":
		if len(parts) > 1 {
			ev.setColorScheme(parts[1])
		}
	default:
		ev.statusMessage = "Unknown command: " + parts[0]
		ev.statusError = true
	}
}

func (ev *EditorViewer) saveFile(parts []string) {
	bs := ev.buffer

	filename := bs.Buffer.GetFilename()
	if len(parts) > 1 {
		filename = parts[1]
	}

	if filename == "" {
		ev.statusMessage = "No filename"
		ev.statusError = true
		return
	}

	err := bs.Buffer.SaveToFile(filename)
	if err != nil {
		ev.statusMessage = "Error saving: " + err.Error()
		ev.statusError = true
		return
	}

	ev.statusMessage = fmt.Sprintf("Written: %s", filename)
	ev.statusError = false
}

func (ev *EditorViewer) openFile(filename string) {
	err := ev.buffer.Buffer.LoadFromFile(filename)
	if err != nil {
		ev.statusMessage = "Error opening: " + err.Error()
		ev.statusError = true
		return
	}

	// Update highlighter
	lang := highlight.DetectLanguage(filename)
	scheme := highlight.GetScheme(ev.config.ColorScheme)
	ev.buffer.Highlighter = highlight.NewHighlighter(lang, scheme)

	ev.buffer.CursorX = 0
	ev.buffer.CursorY = 0
	ev.buffer.ScrollX = 0
	ev.buffer.ScrollY = 0

	ev.statusMessage = fmt.Sprintf("Opened: %s", filename)
	ev.statusError = false
}

func (ev *EditorViewer) handleSetCommand(args []string) {
	if len(args) == 0 {
		return
	}

	for _, arg := range args {
		if strings.HasPrefix(arg, "tabstop=") || strings.HasPrefix(arg, "ts=") {
			var val int
			if strings.HasPrefix(arg, "tabstop=") {
				fmt.Sscanf(arg, "tabstop=%d", &val)
			} else {
				fmt.Sscanf(arg, "ts=%d", &val)
			}
			if val > 0 && val <= 16 {
				ev.config.TabSize = val
				ev.statusMessage = fmt.Sprintf("tabstop=%d", val)
			}
		} else if arg == "number" || arg == "nu" {
			ev.config.ShowLineNums = true
			ev.statusMessage = "Line numbers on"
		} else if arg == "nonumber" || arg == "nonu" {
			ev.config.ShowLineNums = false
			ev.statusMessage = "Line numbers off"
		} else if arg == "syntax" {
			ev.config.SyntaxEnabled = true
			ev.statusMessage = "Syntax highlighting on"
		} else if arg == "nosyntax" {
			ev.config.SyntaxEnabled = false
			ev.statusMessage = "Syntax highlighting off"
		}
	}
}

func (ev *EditorViewer) setSyntax(lang string) {
	var language highlight.Language

	switch strings.ToLower(lang) {
	case "go", "golang":
		language = &highlight.GoLanguage{}
	case "python", "py":
		language = &highlight.PythonLanguage{}
	case "json":
		language = &highlight.JSONLanguage{}
	case "yaml", "yml":
		language = &highlight.YAMLLanguage{}
	case "bash", "sh":
		language = &highlight.BashLanguage{}
	case "markdown", "md":
		language = &highlight.MarkdownLanguage{}
	case "html", "htm":
		language = &highlight.HTMLLanguage{}
	case "ual":
		language = &highlight.UALLanguage{}
	default:
		language = &highlight.PlainTextLanguage{}
	}

	scheme := highlight.GetScheme(ev.config.ColorScheme)
	ev.buffer.Highlighter = highlight.NewHighlighter(language, scheme)
	ev.statusMessage = fmt.Sprintf("Syntax: %s", lang)
}

func (ev *EditorViewer) setColorScheme(name string) {
	scheme := highlight.GetScheme(name)
	if ev.buffer.Highlighter != nil {
		ev.buffer.Highlighter.SetColorScheme(scheme)
	}
	ev.config.ColorScheme = name
	ev.statusMessage = fmt.Sprintf("Colorscheme: %s", name)
}

// Helper functions
func (ev *EditorViewer) clampCursor() {
	bs := ev.buffer

	if bs.CursorY < 0 {
		bs.CursorY = 0
	}
	if bs.CursorY >= bs.Buffer.LineCount() {
		bs.CursorY = bs.Buffer.LineCount() - 1
	}

	line := bs.Buffer.GetLine(bs.CursorY)
	maxX := len([]rune(line))
	if ev.mode != editor.ModeInsert && maxX > 0 {
		maxX--
	}
	if bs.CursorX > maxX {
		bs.CursorX = maxX
	}
	if bs.CursorX < 0 {
		bs.CursorX = 0
	}
}

func (ev *EditorViewer) adjustScroll() {
	bs := ev.buffer
	editorHeight := ev.height - 4

	// Vertical scroll
	if bs.CursorY < bs.ScrollY {
		bs.ScrollY = bs.CursorY
	}
	if bs.CursorY >= bs.ScrollY+editorHeight {
		bs.ScrollY = bs.CursorY - editorHeight + 1
	}

	// Horizontal scroll
	lineNumWidth := 4
	if ev.config.ShowLineNums {
		lineNumWidth = len(fmt.Sprintf("%d", bs.Buffer.LineCount())) + 1
		if lineNumWidth < 4 {
			lineNumWidth = 4
		}
	}
	textWidth := ev.width - lineNumWidth

	if bs.CursorX < bs.ScrollX {
		bs.ScrollX = bs.CursorX
	}
	if bs.CursorX >= bs.ScrollX+textWidth {
		bs.ScrollX = bs.CursorX - textWidth + 1
	}
}

// Close cleans up resources
func (ev *EditorViewer) Close() {
	// Nothing to cleanup for editor viewer
}

// NeedsDraw returns whether the viewer needs redrawing
func (ev *EditorViewer) NeedsDraw() bool {
	return ev.needsDraw
}

// SetNeedsDraw marks the viewer as needing redraw
func (ev *EditorViewer) SetNeedsDraw(need bool) {
	ev.needsDraw = need
}

// CanScroll returns whether this viewer supports scrolling
func (ev *EditorViewer) CanScroll() bool {
	return true
}

// GetScrollInfo returns scroll position info
func (ev *EditorViewer) GetScrollInfo() (currentLine, totalLines int) {
	return ev.buffer.CursorY, ev.buffer.Buffer.LineCount()
}

// Scroll moves the view by the specified lines
func (ev *EditorViewer) Scroll(lines int) {
	for i := 0; i < abs(lines); i++ {
		if lines > 0 {
			ev.moveCursorDown()
		} else {
			ev.moveCursorUp()
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
