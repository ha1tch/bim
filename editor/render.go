package editor

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/ha1tch/bim/highlight"
)

// Draw renders the entire editor screen
func (e *Editor) Draw() {
	e.screen.Clear()

	// Draw tab bar if multiple buffers
	if len(e.buffers) > 1 {
		e.drawTabBar()
	}

	// Draw main editor area
	e.drawEditor()

	// Draw status line
	e.drawStatusLine()

	// Draw command/search line if in those modes
	if e.mode == ModeCommand || e.mode == ModeSearch {
		e.drawCommandLine()
	}

	e.screen.Show()
}

// drawTabBar renders the tab bar
func (e *Editor) drawTabBar() {
	style := tcell.StyleDefault.Background(tcell.ColorDarkGray)

	// Clear tab bar line
	for x := 0; x < e.width; x++ {
		e.screen.SetContent(x, 0, ' ', nil, style)
	}

	x := 0
	for i, bs := range e.buffers {
		name := bs.Buffer.GetDisplayName()
		if bs.Buffer.IsModified() {
			name += " [+]"
		}

		// Add padding
		tabText := fmt.Sprintf(" %s ", name)

		// Choose style based on active/inactive
		tabStyle := style
		if i == e.currentBuffer {
			tabStyle = tcell.StyleDefault.
				Background(tcell.ColorBlue).
				Foreground(tcell.ColorWhite)
		}

		// Draw tab
		for _, ch := range tabText {
			if x < e.width {
				e.screen.SetContent(x, 0, ch, nil, tabStyle)
				x++
			}
		}

		// Separator
		if x < e.width {
			e.screen.SetContent(x, 0, '│', nil, style)
			x++
		}
	}
}

// drawEditor renders the main editor content
func (e *Editor) drawEditor() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	startY := 0
	if len(e.buffers) > 1 {
		startY = e.tabBarHeight
	}

	// Calculate editor area
	editorHeight := e.height - startY - 2 // -2 for status line and command line

	// Line number width
	lineNumWidth := 0
	if e.config.ShowLineNums {
		lineNumWidth = len(fmt.Sprintf("%d", bs.Buffer.LineCount())) + 1
		if lineNumWidth < 4 {
			lineNumWidth = 4
		}
	}

	// Text area width
	textWidth := e.width - lineNumWidth

	// Adjust scroll to keep cursor visible
	e.adjustScroll(editorHeight, textWidth)

	// Draw each visible line
	for screenY := 0; screenY < editorHeight; screenY++ {
		bufferY := bs.ScrollY + screenY
		y := startY + screenY

		if bufferY < bs.Buffer.LineCount() {
			// Draw line number
			if e.config.ShowLineNums {
				lineNumStyle := tcell.StyleDefault.Foreground(tcell.ColorYellow)
				lineNumStr := fmt.Sprintf("%*d ", lineNumWidth-1, bufferY+1)
				for i, ch := range lineNumStr {
					e.screen.SetContent(i, y, ch, nil, lineNumStyle)
				}
			}

			// Draw line content with syntax highlighting
			line := bs.Buffer.GetLine(bufferY)
			e.drawLine(lineNumWidth, y, line, bufferY, textWidth)
		} else {
			// Draw empty line indicator
			if e.config.ShowLineNums {
				for i := 0; i < lineNumWidth; i++ {
					e.screen.SetContent(i, y, ' ', nil, tcell.StyleDefault)
				}
			}
			e.screen.SetContent(lineNumWidth, y, '~', nil, tcell.StyleDefault.Foreground(tcell.ColorBlue))
		}
	}

	// Position cursor
	cursorScreenX := lineNumWidth + bs.CursorX - bs.ScrollX
	cursorScreenY := startY + bs.CursorY - bs.ScrollY

	// Clamp cursor to visible area
	if cursorScreenX >= 0 && cursorScreenX < e.width &&
		cursorScreenY >= startY && cursorScreenY < startY+editorHeight {
		e.screen.ShowCursor(cursorScreenX, cursorScreenY)
	} else {
		e.screen.HideCursor()
	}
}

// drawLine renders a single line with syntax highlighting
func (e *Editor) drawLine(startX, y int, line string, lineNum int, maxWidth int) {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	// Get highlighted tokens
	var tokens []struct {
		text  string
		style tcell.Style
	}

	if bs.Highlighter != nil && e.config.SyntaxEnabled {
		hlTokens := bs.Highlighter.HighlightLine(lineNum, line)
		for _, tok := range hlTokens {
			tokens = append(tokens, struct {
				text  string
				style tcell.Style
			}{tok.Text, tok.Style})
		}
	} else {
		tokens = append(tokens, struct {
			text  string
			style tcell.Style
		}{line, tcell.StyleDefault})
	}

	// Check for visual selection
	inVisual := e.mode == ModeVisual || e.mode == ModeVisualLine
	var selStartX, selEndX int
	selActive := false

	if inVisual {
		startLine, endLine := bs.VisualStart.Y, bs.CursorY
		startCol, endCol := bs.VisualStart.X, bs.CursorX

		if startLine > endLine || (startLine == endLine && startCol > endCol) {
			startLine, endLine = endLine, startLine
			startCol, endCol = endCol, startCol
		}

		if e.mode == ModeVisualLine {
			if lineNum >= startLine && lineNum <= endLine {
				selActive = true
				selStartX = 0
				selEndX = len([]rune(line))
			}
		} else {
			if lineNum >= startLine && lineNum <= endLine {
				selActive = true
				if lineNum == startLine && lineNum == endLine {
					selStartX = startCol
					selEndX = endCol + 1
				} else if lineNum == startLine {
					selStartX = startCol
					selEndX = len([]rune(line))
				} else if lineNum == endLine {
					selStartX = 0
					selEndX = endCol + 1
				} else {
					selStartX = 0
					selEndX = len([]rune(line))
				}
			}
		}
	}

	// Check for search highlight
	searchMatches := make(map[int]bool)
	for _, match := range e.searchState.Matches {
		if match.Line == lineNum {
			for x := match.Start; x < match.End; x++ {
				searchMatches[x] = true
			}
		}
	}

	// Render tokens
	x := startX
	col := 0 // Column in the line (character position)

	for _, tok := range tokens {
		for _, ch := range tok.text {
			// Apply scroll offset
			displayCol := col - bs.ScrollX

			if displayCol >= 0 && displayCol < maxWidth {
				style := tok.style

				// Apply selection highlight
				if selActive && col >= selStartX && col < selEndX {
					style = style.Background(tcell.ColorDarkBlue)
				}

				// Apply search highlight
				if searchMatches[col] {
					style = style.Background(tcell.ColorYellow).Foreground(tcell.ColorBlack)
				}

				// Handle tab character
				if ch == '\t' {
					tabWidth := e.config.TabSize - (col % e.config.TabSize)
					for t := 0; t < tabWidth && x < startX+maxWidth; t++ {
						e.screen.SetContent(x, y, ' ', nil, style)
						x++
					}
				} else {
					e.screen.SetContent(x, y, ch, nil, style)
					x++
				}
			}
			col++
		}
	}

	// Fill rest of line with spaces (for selection highlight)
	if selActive && col >= selStartX && col < selEndX {
		style := tcell.StyleDefault.Background(tcell.ColorDarkBlue)
		for x < startX+maxWidth {
			e.screen.SetContent(x, y, ' ', nil, style)
			x++
		}
	}
}

// drawStatusLine renders the status line
func (e *Editor) drawStatusLine() {
	y := e.height - 2

	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	// Status bar background - use 256-color palette for consistent dark gray
	// Color 236 is #303030, much darker than ColorDarkGray on most terminals
	statusBg := tcell.Color236

	// Mode indicator style
	modeStyle := tcell.StyleDefault.Background(tcell.ColorGreen).Foreground(tcell.ColorBlack)
	switch e.mode {
	case ModeInsert:
		modeStyle = tcell.StyleDefault.Background(tcell.ColorBlue).Foreground(tcell.ColorWhite)
	case ModeVisual, ModeVisualLine:
		modeStyle = tcell.StyleDefault.Background(tcell.ColorPurple).Foreground(tcell.ColorWhite)
	case ModeCommand, ModeSearch:
		modeStyle = tcell.StyleDefault.Background(tcell.ColorYellow).Foreground(tcell.ColorBlack)
	}

	// Build status line components
	modeStr := fmt.Sprintf(" %s ", e.mode.String())
	filename := bs.Buffer.GetDisplayName()
	if bs.Buffer.IsModified() {
		filename += " [+]"
	}

	position := fmt.Sprintf(" %d:%d ", bs.CursorY+1, bs.CursorX+1)

	// Language indicator
	langName := "Plain"
	if bs.Highlighter != nil {
		langName = bs.Highlighter.GetLanguage().Name()
	}
	langStr := fmt.Sprintf(" %s ", langName)

	// Calculate widths
	rightPart := position + langStr
	leftWidth := len(modeStr) + len(filename) + 2
	rightWidth := len(rightPart)
	middleWidth := e.width - leftWidth - rightWidth

	// Draw mode
	x := 0
	for _, ch := range modeStr {
		e.screen.SetContent(x, y, ch, nil, modeStyle)
		x++
	}

	// Draw filename
	fileStyle := tcell.StyleDefault.Background(statusBg)
	e.screen.SetContent(x, y, ' ', nil, fileStyle)
	x++
	for _, ch := range filename {
		e.screen.SetContent(x, y, ch, nil, fileStyle)
		x++
	}
	e.screen.SetContent(x, y, ' ', nil, fileStyle)
	x++

	// Fill middle with status message or spaces
	middleStyle := tcell.StyleDefault.Background(statusBg)
	if e.statusError {
		middleStyle = middleStyle.Foreground(tcell.ColorRed)
	}

	msg := e.statusMessage
	if len(msg) > middleWidth {
		msg = msg[:middleWidth]
	}

	for _, ch := range msg {
		e.screen.SetContent(x, y, ch, nil, middleStyle)
		x++
	}
	for x < e.width-rightWidth {
		e.screen.SetContent(x, y, ' ', nil, middleStyle)
		x++
	}

	// Draw position
	posStyle := tcell.StyleDefault.Background(statusBg)
	for _, ch := range position {
		e.screen.SetContent(x, y, ch, nil, posStyle)
		x++
	}

	// Draw language - slightly lighter accent
	langStyle := tcell.StyleDefault.Background(tcell.Color240).Foreground(tcell.ColorWhite)
	for _, ch := range langStr {
		e.screen.SetContent(x, y, ch, nil, langStyle)
		x++
	}
}

// drawCommandLine renders the command/search input line
func (e *Editor) drawCommandLine() {
	y := e.height - 1
	style := tcell.StyleDefault

	// Clear line
	for x := 0; x < e.width; x++ {
		e.screen.SetContent(x, y, ' ', nil, style)
	}

	// Draw prefix
	prefix := ':'
	if e.mode == ModeSearch {
		if e.searchState.Direction > 0 {
			prefix = '/'
		} else {
			prefix = '?'
		}
	}

	e.screen.SetContent(0, y, prefix, nil, style)

	// Draw command buffer
	x := 1
	for _, ch := range e.commandBuffer {
		if x < e.width {
			e.screen.SetContent(x, y, ch, nil, style)
			x++
		}
	}

	// Position cursor on command line
	e.screen.ShowCursor(1+len([]rune(e.commandBuffer)), y)
}

// adjustScroll adjusts scroll position to keep cursor visible
func (e *Editor) adjustScroll(editorHeight, textWidth int) {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	// Vertical scroll
	if bs.CursorY < bs.ScrollY {
		bs.ScrollY = bs.CursorY
	}
	if bs.CursorY >= bs.ScrollY+editorHeight {
		bs.ScrollY = bs.CursorY - editorHeight + 1
	}

	// Horizontal scroll
	if bs.CursorX < bs.ScrollX {
		bs.ScrollX = bs.CursorX
	}
	if bs.CursorX >= bs.ScrollX+textWidth {
		bs.ScrollX = bs.CursorX - textWidth + 1
	}

	// Clamp scroll values
	if bs.ScrollY < 0 {
		bs.ScrollY = 0
	}
	if bs.ScrollX < 0 {
		bs.ScrollX = 0
	}
}

// Refresh forces a screen refresh
func (e *Editor) Refresh() {
	e.screen.Sync()
}

// ExecuteCommand executes a colon command
func (e *Editor) ExecuteCommand(cmd string) {
	cmd = strings.TrimSpace(cmd)
	if cmd == "" {
		return
	}

	parts := strings.SplitN(cmd, " ", 2)
	command := parts[0]
	var arg string
	if len(parts) > 1 {
		arg = parts[1]
	}

	switch command {
	case "q", "quit":
		if !e.CloseCurrentBuffer() {
			// Error message already set
		}

	case "q!", "quit!":
		bs := e.CurrentBuffer()
		if bs != nil {
			bs.Buffer.SetModified(false)
		}
		e.CloseCurrentBuffer()

	case "w", "write":
		if arg != "" {
			e.SaveAs(arg)
		} else {
			e.Save()
		}

	case "wq":
		if err := e.Save(); err == nil {
			e.CloseCurrentBuffer()
		}

	case "e", "edit":
		if arg != "" {
			if err := e.OpenFile(arg); err != nil {
				e.SetStatus(fmt.Sprintf("Error: %v", err), true)
			}
		} else {
			// :e without argument - reload current file if it has one
			bs := e.CurrentBuffer()
			if bs != nil && bs.Buffer.GetFilename() != "" {
				filename := bs.Buffer.GetFilename()
				if err := bs.Buffer.LoadFromFile(filename); err != nil {
					e.SetStatus(fmt.Sprintf("Error reloading: %v", err), true)
				} else {
					if bs.Highlighter != nil {
						bs.Highlighter.InvalidateAll()
					}
					e.SetStatus(fmt.Sprintf("Reloaded: %s", filename), false)
				}
			} else {
				e.SetStatus("No filename - use :e <filename> or :w <filename>", true)
			}
		}

	case "enew":
		// Create new empty buffer
		e.NewBuffer()
		e.SetStatus(fmt.Sprintf("New buffer %d", len(e.buffers)), false)

	case "new":
		// In vim this creates a split, but we just create a new buffer
		if arg != "" {
			if err := e.OpenFile(arg); err != nil {
				e.SetStatus(fmt.Sprintf("Error: %v", err), true)
			}
		} else {
			e.NewBuffer()
			e.SetStatus(fmt.Sprintf("New buffer %d", len(e.buffers)), false)
		}

	case "tabnew", "tabedit", "tabe":
		// Vim tab commands - we treat tabs as buffers
		if arg != "" {
			if err := e.OpenFile(arg); err != nil {
				e.SetStatus(fmt.Sprintf("Error: %v", err), true)
			}
		} else {
			e.NewBuffer()
			e.SetStatus(fmt.Sprintf("New buffer %d", len(e.buffers)), false)
		}

	case "tabn", "tabnext":
		e.NextBuffer()

	case "tabp", "tabprev", "tabprevious":
		e.PrevBuffer()

	case "bn", "bnext":
		e.NextBuffer()

	case "bp", "bprev":
		e.PrevBuffer()

	case "bd", "bdelete", "tabc", "tabclose":
		e.CloseCurrentBuffer()

	case "b", "buffer":
		if arg == "" {
			// No argument - show current buffer info
			e.SetStatus(fmt.Sprintf("Buffer %d of %d", e.currentBuffer+1, len(e.buffers)), false)
		} else if bufNum, err := parseInt(arg); err == nil {
			// Switch to buffer by number (1-indexed like vim)
			if bufNum >= 1 && bufNum <= len(e.buffers) {
				e.SwitchToBuffer(bufNum - 1)
			} else {
				e.SetStatus(fmt.Sprintf("Buffer %d does not exist", bufNum), true)
			}
		} else {
			// Switch to buffer by partial name match
			e.switchToBufferByName(arg)
		}

	case "ls", "buffers":
		e.listBuffers()

	case "set":
		e.handleSetCommand(arg)

	case "syntax":
		if arg == "on" {
			e.config.SyntaxEnabled = true
			e.SetStatus("Syntax highlighting enabled", false)
		} else if arg == "off" {
			e.config.SyntaxEnabled = false
			e.SetStatus("Syntax highlighting disabled", false)
		}

	case "colorscheme", "colo":
		if arg != "" {
			e.config.ColorScheme = arg
			bs := e.CurrentBuffer()
			if bs != nil && bs.Highlighter != nil {
				bs.Highlighter.SetColorScheme(GetSchemeByName(arg))
			}
			e.SetStatus(fmt.Sprintf("Color scheme: %s", arg), false)
		} else {
			e.SetStatus(fmt.Sprintf("Current: %s", e.config.ColorScheme), false)
		}

	default:
		// Check for line number
		if lineNum := parseLineNumber(cmd); lineNum > 0 {
			e.gotoLine(lineNum)
		} else {
			// Check for search and replace: s/pattern/replacement/
			if strings.HasPrefix(cmd, "s/") {
				e.handleSearchReplace(cmd)
			} else {
				e.SetStatus(fmt.Sprintf("Unknown command: %s", command), true)
			}
		}
	}
}

// handleSetCommand handles :set commands
func (e *Editor) handleSetCommand(arg string) {
	switch arg {
	case "number", "nu":
		e.config.ShowLineNums = true
		e.SetStatus("Line numbers enabled", false)
	case "nonumber", "nonu":
		e.config.ShowLineNums = false
		e.SetStatus("Line numbers disabled", false)
	case "":
		// Show current settings
		e.SetStatus(fmt.Sprintf("number=%v tabsize=%d", e.config.ShowLineNums, e.config.TabSize), false)
	default:
		if strings.HasPrefix(arg, "tabstop=") || strings.HasPrefix(arg, "ts=") {
			var n int
			if _, err := fmt.Sscanf(arg, "tabstop=%d", &n); err == nil {
				e.config.TabSize = n
			} else if _, err := fmt.Sscanf(arg, "ts=%d", &n); err == nil {
				e.config.TabSize = n
			}
			e.SetStatus(fmt.Sprintf("Tab size: %d", e.config.TabSize), false)
		} else {
			e.SetStatus(fmt.Sprintf("Unknown option: %s", arg), true)
		}
	}
}

// handleSearchReplace handles :s/pattern/replacement/ commands
func (e *Editor) handleSearchReplace(cmd string) {
	// Parse s/pattern/replacement/flags
	parts := strings.Split(cmd[2:], "/")
	if len(parts) < 2 {
		e.SetStatus("Invalid substitute command", true)
		return
	}

	pattern := parts[0]
	replacement := parts[1]
	global := len(parts) > 2 && strings.Contains(parts[2], "g")

	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	e.SaveUndo()

	line := bs.Buffer.GetLine(bs.CursorY)
	var newLine string

	if global {
		newLine = strings.ReplaceAll(line, pattern, replacement)
	} else {
		newLine = strings.Replace(line, pattern, replacement, 1)
	}

	if newLine != line {
		bs.Buffer.SetLine(bs.CursorY, newLine)
		if bs.Highlighter != nil {
			bs.Highlighter.InvalidateCache(bs.CursorY)
		}
		e.SetStatus("Substitution done", false)
	} else {
		e.SetStatus("Pattern not found", true)
	}
}

// gotoLine moves cursor to a specific line
func (e *Editor) gotoLine(lineNum int) {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	lineNum-- // Convert to 0-indexed
	if lineNum < 0 {
		lineNum = 0
	}
	if lineNum >= bs.Buffer.LineCount() {
		lineNum = bs.Buffer.LineCount() - 1
	}

	bs.CursorY = lineNum
	bs.CursorX = 0
}

// parseLineNumber attempts to parse a line number from a string
func parseLineNumber(s string) int {
	var n int
	if _, err := fmt.Sscanf(s, "%d", &n); err == nil {
		return n
	}
	return 0
}

// parseInt parses an integer, returns error if not a valid number
func parseInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}

// switchToBufferByName switches to a buffer by partial name match
func (e *Editor) switchToBufferByName(name string) {
	name = strings.ToLower(name)
	for i, bs := range e.buffers {
		bufName := strings.ToLower(bs.Buffer.GetDisplayName())
		filename := strings.ToLower(bs.Buffer.GetFilename())
		if strings.Contains(bufName, name) || strings.Contains(filename, name) {
			e.SwitchToBuffer(i)
			return
		}
	}
	e.SetStatus(fmt.Sprintf("No buffer matching '%s'", name), true)
}

// listBuffers shows a list of all open buffers
func (e *Editor) listBuffers() {
	var lines []string
	for i, bs := range e.buffers {
		marker := " "
		if i == e.currentBuffer {
			marker = "%"
		}
		if i == e.alternateBuffer {
			if marker == "%" {
				marker = "%#"
			} else {
				marker = "#"
			}
		}
		modified := ""
		if bs.Buffer.IsModified() {
			modified = " [+]"
		}
		lines = append(lines, fmt.Sprintf("%2s%d: %s%s", marker, i+1, bs.Buffer.GetDisplayName(), modified))
	}
	e.SetStatus(strings.Join(lines, " | "), false)
}

// GetSchemeByName returns a color scheme by name
func GetSchemeByName(name string) highlight.ColorScheme {
	return highlight.GetScheme(name)
}
