package editor

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
)

// HandleEvent processes a tcell event
func (e *Editor) HandleEvent(ev tcell.Event) {
	switch ev := ev.(type) {
	case *tcell.EventKey:
		e.handleKeyEvent(ev)
	case *tcell.EventResize:
		w, h := ev.Size()
		e.UpdateSize(w, h)
		e.screen.Sync()
	}
}

// handleKeyEvent processes keyboard input
func (e *Editor) handleKeyEvent(ev *tcell.EventKey) {
	// Clear status message on key press (except in command mode)
	if e.mode != ModeCommand && e.mode != ModeSearch {
		e.statusMessage = ""
		e.statusError = false
	}

	switch e.mode {
	case ModeNormal:
		e.handleNormalMode(ev)
	case ModeInsert:
		e.handleInsertMode(ev)
	case ModeVisual, ModeVisualLine:
		e.handleVisualMode(ev)
	case ModeCommand:
		e.handleCommandMode(ev)
	case ModeSearch:
		e.handleSearchMode(ev)
	}
}

// handleNormalMode processes keys in normal mode
func (e *Editor) handleNormalMode(ev *tcell.EventKey) {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	key := ev.Key()
	ch := ev.Rune()

	// Handle modifiers
	if ev.Modifiers()&tcell.ModCtrl != 0 {
		switch key {
		case tcell.KeyCtrlN:
			e.NextBuffer()
			return
		case tcell.KeyCtrlP:
			e.PrevBuffer()
			return
		case tcell.KeyCtrlR:
			e.Redo()
			return
		case tcell.KeyCtrlU:
			// Page up
			e.pageUp()
			return
		case tcell.KeyCtrlD:
			// Page down
			e.pageDown()
			return
		case tcell.KeyCtrlG:
			// Show file info
			e.showFileInfo()
			return
		case tcell.KeyCtrlBackslash:
			// Ctrl+^ (alternate buffer) - some terminals send this as Ctrl+\
			e.AlternateBuffer()
			return
		}
		// Ctrl+6 / Ctrl+^ for alternate buffer (ASCII 0x1E = 30)
		if ch == 0x1E || ch == '6' || ch == '^' {
			e.AlternateBuffer()
			return
		}
	}

	// Handle Alt key for buffer switching
	if ev.Modifiers()&tcell.ModAlt != 0 {
		if ch >= '0' && ch <= '9' {
			idx := int(ch - '0')
			if idx == 0 {
				idx = 10
			}
			idx-- // Convert to 0-indexed
			e.SwitchToBuffer(idx)
			return
		}
	}

	switch key {
	case tcell.KeyEscape:
		// Cancel any pending key and stay in normal mode
		e.pendingKey = 0
		return

	case tcell.KeyEnter:
		// Move to start of next line
		if bs.CursorY < bs.Buffer.LineCount()-1 {
			bs.CursorY++
			bs.CursorX = 0
		}

	case tcell.KeyBackspace, tcell.KeyBackspace2:
		// Move left
		if bs.CursorX > 0 {
			bs.CursorX--
		}

	case tcell.KeyUp:
		e.moveCursorUp()

	case tcell.KeyDown:
		e.moveCursorDown()

	case tcell.KeyLeft:
		e.moveCursorLeft()

	case tcell.KeyRight:
		e.moveCursorRight()

	case tcell.KeyHome:
		bs.CursorX = 0

	case tcell.KeyEnd:
		bs.CursorX = len([]rune(bs.Buffer.GetLine(bs.CursorY)))
		if bs.CursorX > 0 {
			bs.CursorX--
		}

	case tcell.KeyPgUp:
		e.pageUp()

	case tcell.KeyPgDn:
		e.pageDown()

	case tcell.KeyRune:
		e.handleNormalModeRune(ch)
	}
}

// handleNormalModeRune processes character input in normal mode
func (e *Editor) handleNormalModeRune(ch rune) {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	// Handle pending key sequences (e.g., g-prefix commands)
	if e.pendingKey == 'g' {
		e.pendingKey = 0
		switch ch {
		case 'g':
			// gg - go to beginning of file
			bs.CursorY = 0
			bs.CursorX = 0
		case 't':
			// gt - next buffer (vim tab-like)
			e.NextBuffer()
		case 'T':
			// gT - previous buffer (vim tab-like)
			e.PrevBuffer()
		default:
			// Unknown g-command, ignore
		}
		return
	}

	switch ch {
	// Movement
	case 'h':
		e.moveCursorLeft()
	case 'j':
		e.moveCursorDown()
	case 'k':
		e.moveCursorUp()
	case 'l':
		e.moveCursorRight()

	// Word movement
	case 'w':
		e.WordForward()
	case 'b':
		e.WordBackward()
	case 'e':
		e.EndOfWord()

	// Line movement
	case '0':
		bs.CursorX = 0
	case '^':
		e.moveToFirstNonBlank()
	case '$':
		line := bs.Buffer.GetLine(bs.CursorY)
		bs.CursorX = len([]rune(line))
		if bs.CursorX > 0 {
			bs.CursorX--
		}

	// Document movement
	case 'g':
		// Set pending key for g-prefix commands
		e.pendingKey = 'g'
		return
	case 'G':
		bs.CursorY = bs.Buffer.LineCount() - 1
		bs.CursorX = 0

	// Mode switching
	case 'i':
		e.mode = ModeInsert
	case 'I':
		e.moveToFirstNonBlank()
		e.mode = ModeInsert
	case 'a':
		// Append after cursor
		line := bs.Buffer.GetLine(bs.CursorY)
		if len(line) > 0 && bs.CursorX < len([]rune(line)) {
			bs.CursorX++
		}
		e.mode = ModeInsert
	case 'A':
		// Append at end of line
		bs.CursorX = len([]rune(bs.Buffer.GetLine(bs.CursorY)))
		e.mode = ModeInsert
	case 'o':
		// Open line below
		e.SaveUndo()
		bs.Buffer.InsertLine(bs.CursorY+1, "")
		bs.CursorY++
		bs.CursorX = 0
		e.mode = ModeInsert
		if bs.Highlighter != nil {
			bs.Highlighter.InvalidateCache(bs.CursorY)
		}
	case 'O':
		// Open line above
		e.SaveUndo()
		bs.Buffer.InsertLine(bs.CursorY, "")
		bs.CursorX = 0
		e.mode = ModeInsert
		if bs.Highlighter != nil {
			bs.Highlighter.InvalidateCache(bs.CursorY)
		}

	// Visual mode
	case 'v':
		e.mode = ModeVisual
		bs.VisualStart.X = bs.CursorX
		bs.VisualStart.Y = bs.CursorY
	case 'V':
		e.mode = ModeVisualLine
		bs.VisualStart.X = 0
		bs.VisualStart.Y = bs.CursorY

	// Editing
	case 'x':
		// Delete character under cursor
		e.SaveUndo()
		line := []rune(bs.Buffer.GetLine(bs.CursorY))
		if len(line) > 0 && bs.CursorX < len(line) {
			e.YankToRegister('"', string(line[bs.CursorX]), false)
			bs.Buffer.DeleteChar(bs.CursorY, bs.CursorX)
			if bs.CursorX >= len([]rune(bs.Buffer.GetLine(bs.CursorY))) && bs.CursorX > 0 {
				bs.CursorX--
			}
			if bs.Highlighter != nil {
				bs.Highlighter.InvalidateCache(bs.CursorY)
			}
		}

	case 'r':
		// Replace single character - wait for next char
		// This is simplified - a full implementation would wait for the next key
		e.SetStatus("Replace mode not fully implemented", true)

	case 'd':
		// Delete (simplified - just delete line for 'dd')
		// A full implementation would handle d + motion
		e.SetStatus("Press dd to delete line", false)

	case 'y':
		// Yank (simplified - just yank line for 'yy')
		e.SetStatus("Press yy to yank line", false)

	case 'p':
		e.Put(true)
	case 'P':
		e.Put(false)

	case 'u':
		e.Undo()

	// Search
	case '/':
		e.mode = ModeSearch
		e.searchState.Direction = 1
		e.commandBuffer = ""
	case '?':
		e.mode = ModeSearch
		e.searchState.Direction = -1
		e.commandBuffer = ""
	case 'n':
		e.SearchNext()
	case 'N':
		e.SearchPrev()

	// Command mode
	case ':':
		e.mode = ModeCommand
		e.commandBuffer = ""

	// Join lines
	case 'J':
		e.joinLines()

	// Center screen
	case 'z':
		e.centerScreen()
	}
}

// handleInsertMode processes keys in insert mode
func (e *Editor) handleInsertMode(ev *tcell.EventKey) {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	key := ev.Key()

	switch key {
	case tcell.KeyEscape:
		// Return to normal mode
		e.mode = ModeNormal
		if bs.CursorX > 0 {
			bs.CursorX--
		}
		return

	case tcell.KeyEnter:
		e.SaveUndo()
		bs.Buffer.InsertNewLine(bs.CursorY, bs.CursorX)
		bs.CursorY++
		bs.CursorX = 0
		if bs.Highlighter != nil {
			bs.Highlighter.InvalidateCache(bs.CursorY - 1)
		}

	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if bs.CursorX > 0 || bs.CursorY > 0 {
			e.SaveUndo()
			bs.CursorY, bs.CursorX = bs.Buffer.Backspace(bs.CursorY, bs.CursorX)
			if bs.Highlighter != nil {
				bs.Highlighter.InvalidateCache(bs.CursorY)
			}
		}

	case tcell.KeyDelete:
		line := []rune(bs.Buffer.GetLine(bs.CursorY))
		if bs.CursorX < len(line) {
			e.SaveUndo()
			bs.Buffer.DeleteChar(bs.CursorY, bs.CursorX)
			if bs.Highlighter != nil {
				bs.Highlighter.InvalidateCache(bs.CursorY)
			}
		}

	case tcell.KeyTab:
		e.SaveUndo()
		// Insert spaces for tab
		for i := 0; i < e.config.TabSize; i++ {
			bs.Buffer.InsertChar(bs.CursorY, bs.CursorX, ' ')
			bs.CursorX++
		}
		if bs.Highlighter != nil {
			bs.Highlighter.InvalidateCache(bs.CursorY)
		}

	case tcell.KeyUp:
		e.moveCursorUp()
	case tcell.KeyDown:
		e.moveCursorDown()
	case tcell.KeyLeft:
		e.moveCursorLeft()
	case tcell.KeyRight:
		e.moveCursorRight()
	case tcell.KeyHome:
		bs.CursorX = 0
	case tcell.KeyEnd:
		bs.CursorX = len([]rune(bs.Buffer.GetLine(bs.CursorY)))

	case tcell.KeyRune:
		e.SaveUndo()
		bs.Buffer.InsertChar(bs.CursorY, bs.CursorX, ev.Rune())
		bs.CursorX++
		if bs.Highlighter != nil {
			bs.Highlighter.InvalidateCache(bs.CursorY)
		}
	}
}

// handleVisualMode processes keys in visual mode
func (e *Editor) handleVisualMode(ev *tcell.EventKey) {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	key := ev.Key()
	ch := ev.Rune()

	switch key {
	case tcell.KeyEscape:
		e.mode = ModeNormal
		return

	case tcell.KeyUp:
		e.moveCursorUp()
	case tcell.KeyDown:
		e.moveCursorDown()
	case tcell.KeyLeft:
		e.moveCursorLeft()
	case tcell.KeyRight:
		e.moveCursorRight()

	case tcell.KeyRune:
		switch ch {
		case 'h':
			e.moveCursorLeft()
		case 'j':
			e.moveCursorDown()
		case 'k':
			e.moveCursorUp()
		case 'l':
			e.moveCursorRight()
		case 'w':
			e.WordForward()
		case 'b':
			e.WordBackward()
		case 'e':
			e.EndOfWord()
		case 'y':
			e.YankSelection()
			e.mode = ModeNormal
		case 'd':
			e.deleteSelection()
			e.mode = ModeNormal
		case 'v':
			if e.mode == ModeVisual {
				e.mode = ModeNormal
			}
		case 'V':
			if e.mode == ModeVisualLine {
				e.mode = ModeNormal
			} else {
				e.mode = ModeVisualLine
			}
		case 'g':
			bs.CursorY = 0
			bs.CursorX = 0
		case 'G':
			bs.CursorY = bs.Buffer.LineCount() - 1
		case '0':
			bs.CursorX = 0
		case '$':
			bs.CursorX = len([]rune(bs.Buffer.GetLine(bs.CursorY))) - 1
			if bs.CursorX < 0 {
				bs.CursorX = 0
			}
		}
	}
}

// handleCommandMode processes keys in command mode
func (e *Editor) handleCommandMode(ev *tcell.EventKey) {
	key := ev.Key()

	switch key {
	case tcell.KeyEscape:
		e.mode = ModeNormal
		e.commandBuffer = ""

	case tcell.KeyEnter:
		cmd := e.commandBuffer
		e.mode = ModeNormal
		e.commandBuffer = ""
		e.ExecuteCommand(cmd)

	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if len(e.commandBuffer) > 0 {
			e.commandBuffer = e.commandBuffer[:len(e.commandBuffer)-1]
		} else {
			e.mode = ModeNormal
		}

	case tcell.KeyRune:
		e.commandBuffer += string(ev.Rune())
	}
}

// handleSearchMode processes keys in search mode
func (e *Editor) handleSearchMode(ev *tcell.EventKey) {
	key := ev.Key()

	switch key {
	case tcell.KeyEscape:
		e.mode = ModeNormal
		e.commandBuffer = ""

	case tcell.KeyEnter:
		pattern := e.commandBuffer
		e.mode = ModeNormal
		e.commandBuffer = ""
		e.Search(pattern, e.searchState.Direction)

	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if len(e.commandBuffer) > 0 {
			e.commandBuffer = e.commandBuffer[:len(e.commandBuffer)-1]
		} else {
			e.mode = ModeNormal
		}

	case tcell.KeyRune:
		e.commandBuffer += string(ev.Rune())
	}
}

// Cursor movement helpers

func (e *Editor) moveCursorUp() {
	bs := e.CurrentBuffer()
	if bs != nil && bs.CursorY > 0 {
		bs.CursorY--
		e.clampCursorX()
	}
}

func (e *Editor) moveCursorDown() {
	bs := e.CurrentBuffer()
	if bs != nil && bs.CursorY < bs.Buffer.LineCount()-1 {
		bs.CursorY++
		e.clampCursorX()
	}
}

func (e *Editor) moveCursorLeft() {
	bs := e.CurrentBuffer()
	if bs != nil && bs.CursorX > 0 {
		bs.CursorX--
	}
}

func (e *Editor) moveCursorRight() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	line := bs.Buffer.GetLine(bs.CursorY)
	maxX := len([]rune(line))
	if e.mode == ModeNormal && maxX > 0 {
		maxX-- // In normal mode, cursor can't go past last character
	}
	if bs.CursorX < maxX {
		bs.CursorX++
	}
}

func (e *Editor) clampCursorX() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	line := bs.Buffer.GetLine(bs.CursorY)
	maxX := len([]rune(line))
	if e.mode == ModeNormal && maxX > 0 {
		maxX--
	}
	if bs.CursorX > maxX {
		bs.CursorX = maxX
	}
	if bs.CursorX < 0 {
		bs.CursorX = 0
	}
}

func (e *Editor) moveToFirstNonBlank() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	line := []rune(bs.Buffer.GetLine(bs.CursorY))
	bs.CursorX = 0
	for bs.CursorX < len(line) && (line[bs.CursorX] == ' ' || line[bs.CursorX] == '\t') {
		bs.CursorX++
	}
}

func (e *Editor) pageUp() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	pageSize := e.height - 4 // Approximate
	bs.CursorY -= pageSize
	if bs.CursorY < 0 {
		bs.CursorY = 0
	}
	e.clampCursorX()
}

func (e *Editor) pageDown() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	pageSize := e.height - 4
	bs.CursorY += pageSize
	if bs.CursorY >= bs.Buffer.LineCount() {
		bs.CursorY = bs.Buffer.LineCount() - 1
	}
	e.clampCursorX()
}

func (e *Editor) joinLines() {
	bs := e.CurrentBuffer()
	if bs == nil || bs.CursorY >= bs.Buffer.LineCount()-1 {
		return
	}

	e.SaveUndo()

	currentLine := bs.Buffer.GetLine(bs.CursorY)
	nextLine := bs.Buffer.GetLine(bs.CursorY + 1)

	// Join with a space
	newLine := currentLine + " " + nextLine
	bs.Buffer.SetLine(bs.CursorY, newLine)
	bs.Buffer.DeleteLine(bs.CursorY + 1)

	// Position cursor at join point
	bs.CursorX = len([]rune(currentLine))

	if bs.Highlighter != nil {
		bs.Highlighter.InvalidateCache(bs.CursorY)
	}
}

func (e *Editor) centerScreen() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	editorHeight := e.height - 4
	bs.ScrollY = bs.CursorY - editorHeight/2
	if bs.ScrollY < 0 {
		bs.ScrollY = 0
	}
}

func (e *Editor) deleteSelection() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	// First yank the selection
	e.YankSelection()

	e.SaveUndo()

	startY, endY := bs.VisualStart.Y, bs.CursorY
	if startY > endY {
		startY, endY = endY, startY
	}

	if e.mode == ModeVisualLine {
		// Delete entire lines
		for y := endY; y >= startY; y-- {
			bs.Buffer.DeleteLine(y)
		}
		bs.CursorY = startY
		if bs.CursorY >= bs.Buffer.LineCount() {
			bs.CursorY = bs.Buffer.LineCount() - 1
		}
		bs.CursorX = 0
	} else {
		// Character-wise delete - simplified
		// For now, just delete the lines
		for y := endY; y >= startY; y-- {
			bs.Buffer.DeleteLine(y)
		}
		bs.CursorY = startY
		if bs.CursorY >= bs.Buffer.LineCount() {
			bs.CursorY = bs.Buffer.LineCount() - 1
		}
		bs.CursorX = 0
	}

	if bs.Highlighter != nil {
		bs.Highlighter.InvalidateCache(startY)
	}
}

func (e *Editor) showFileInfo() {
	bs := e.CurrentBuffer()
	if bs == nil {
		return
	}

	filename := bs.Buffer.GetFilename()
	if filename == "" {
		filename = "[No Name]"
	}

	lines := bs.Buffer.LineCount()
	pos := (bs.CursorY * 100) / lines
	if pos > 100 {
		pos = 100
	}

	e.SetStatus(
		fmt.Sprintf("\"%s\" %d lines --%d%%--", filename, lines, pos),
		false,
	)
}
