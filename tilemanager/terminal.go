package tilemanager

// Terminal Viewer Implementation for BIM Tiled View Manager
// Provides terminal functionality with comprehensive key mapping for applications like htop

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"unsafe"

	"github.com/creack/pty"
	"github.com/gdamore/tcell/v2"
	"github.com/hinshun/vt10x"
)

// VT10x mode constants for glyph attributes
const (
	attrBold      = 1 << 0
	attrUnderline = 1 << 1
	attrItalic    = 1 << 2
	attrReverse   = 1 << 3
	attrBlink     = 1 << 4
)

// TerminalViewer implements a terminal emulator within a pane
type TerminalViewer struct {
	title    string
	cmd      *exec.Cmd
	pty      *os.File
	terminal vt10x.Terminal
	running  bool
	mutex    sync.RWMutex
	width    int
	height   int
}

// NewTerminalViewer creates a new terminal viewer with the system shell
func NewTerminalViewer(shell string) (*TerminalViewer, error) {
	if shell == "" {
		shell = os.Getenv("SHELL")
		if shell == "" {
			shell = "/bin/bash"
		}
	}

	// Create command
	cmd := exec.Command(shell)
	cmd.Env = os.Environ()

	// Start the command with a PTY
	ptyFile, err := pty.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("failed to start shell: %v", err)
	}

	// Create VT10x terminal with initial size
	terminal := vt10x.New(vt10x.WithSize(80, 24))

	tv := &TerminalViewer{
		title:    shell,
		cmd:      cmd,
		pty:      ptyFile,
		terminal: terminal,
		running:  true,
		width:    80,
		height:   24,
	}

	// Start reading from PTY and feeding to terminal emulator
	go tv.readLoop()

	return tv, nil
}

func (tv *TerminalViewer) readLoop() {
	buffer := make([]byte, 4096)
	for tv.running {
		n, err := tv.pty.Read(buffer)
		if err != nil {
			if err != io.EOF {
				// Log error but continue running
			}
			tv.running = false
			break
		}

		// Feed the data to the terminal emulator
		// This is where vt10x parses ANSI escape sequences
		tv.terminal.Write(buffer[:n])
	}
}

// Title returns the viewer title
func (tv *TerminalViewer) Title() string {
	if tv.running {
		return tv.title + " [running]"
	}
	return tv.title + " [stopped]"
}

// Draw renders the terminal content
func (tv *TerminalViewer) Draw(screen tcell.Screen, x, y, width, height int) {
	tv.mutex.RLock()
	defer tv.mutex.RUnlock()

	// Update terminal size if changed
	if width != tv.width || height != tv.height {
		tv.resizeTerminal(width, height)
	}

	// Get the terminal view for reading screen content
	view := tv.terminal

	// Get terminal dimensions
	cols, rows := view.Size()

	// Render terminal content using vt10x's cell data
	for row := 0; row < height && row < rows; row++ {
		for col := 0; col < width && col < cols; col++ {
			screenWidth, screenHeight := screen.Size()
			if x+col < screenWidth && y+row < screenHeight {
				// Get cell data from vt10x terminal
				glyph := view.Cell(col, row)

				char := glyph.Char
				if char == 0 {
					char = ' '
				}

				// Convert vt10x colors to tcell colors
				style := tv.convertGlyphStyle(glyph)

				screen.SetContent(x+col, y+row, char, nil, style)
			}
		}
	}

	// Draw cursor if visible
	if view.CursorVisible() {
		cursor := view.Cursor()
		cursorX := x + cursor.X
		cursorY := y + cursor.Y
		screenWidth, screenHeight := screen.Size()

		if cursorX < x+width && cursorY < y+height && cursorX < screenWidth && cursorY < screenHeight {
			// Get current cell content for cursor
			currentRune := ' '
			if cursor.X < cols && cursor.Y < rows {
				glyph := view.Cell(cursor.X, cursor.Y)
				currentRune = glyph.Char
				if currentRune == 0 {
					currentRune = ' '
				}
			}

			cursorStyle := tcell.StyleDefault.Background(tcell.ColorWhite).Foreground(tcell.ColorBlack)
			screen.SetContent(cursorX, cursorY, currentRune, nil, cursorStyle)
		}
	}
}

func (tv *TerminalViewer) convertGlyphStyle(glyph vt10x.Glyph) tcell.Style {
	style := tcell.StyleDefault

	// Convert vt10x colors to tcell colors
	fg := tv.convertVt10xColor(glyph.FG)
	bg := tv.convertVt10xColor(glyph.BG)

	style = style.Foreground(fg).Background(bg)

	// Apply text attributes from Mode field
	mode := glyph.Mode
	if mode&attrBold != 0 {
		style = style.Bold(true)
	}
	if mode&attrUnderline != 0 {
		style = style.Underline(true)
	}
	if mode&attrItalic != 0 {
		style = style.Italic(true)
	}
	if mode&attrReverse != 0 {
		// Swap foreground and background
		style = style.Foreground(bg).Background(fg)
	}
	if mode&attrBlink != 0 {
		style = style.Blink(true)
	}

	return style
}

func (tv *TerminalViewer) convertVt10xColor(color vt10x.Color) tcell.Color {
	// Convert vt10x color constants to tcell colors
	switch color {
	case vt10x.Black:
		return tcell.ColorBlack
	case vt10x.Red:
		return tcell.ColorRed
	case vt10x.Green:
		return tcell.ColorGreen
	case vt10x.Yellow:
		return tcell.ColorYellow
	case vt10x.Blue:
		return tcell.ColorBlue
	case vt10x.Magenta:
		return tcell.ColorPurple
	case vt10x.Cyan:
		return tcell.ColorTeal
	case vt10x.LightGrey:
		return tcell.ColorGray
	case vt10x.DarkGrey:
		return tcell.ColorDarkGray
	case vt10x.LightRed:
		return tcell.ColorRed
	case vt10x.LightGreen:
		return tcell.ColorLime
	case vt10x.LightYellow:
		return tcell.ColorYellow
	case vt10x.LightBlue:
		return tcell.ColorBlue
	case vt10x.LightMagenta:
		return tcell.ColorFuchsia
	case vt10x.LightCyan:
		return tcell.ColorAqua
	case vt10x.White:
		return tcell.ColorWhite
	case vt10x.DefaultFG:
		return tcell.ColorWhite
	case vt10x.DefaultBG:
		return tcell.ColorBlack
	default:
		// For 256-color mode, map to nearest tcell color
		if color < 256 {
			return tcell.Color(color)
		}
		return tcell.ColorWhite
	}
}

func (tv *TerminalViewer) resizeTerminal(width, height int) {
	if width != tv.width || height != tv.height {
		tv.width = width
		tv.height = height

		// Resize the vt10x terminal
		tv.terminal.Resize(width, height)

		// Set PTY size
		if tv.pty != nil {
			setWinsize(tv.pty, width, height)
		}
	}
}

// winsize structure for ioctl
type winsize struct {
	Row uint16
	Col uint16
	X   uint16
	Y   uint16
}

// setWinsize sets the PTY window size
func setWinsize(pty *os.File, width, height int) {
	ws := &winsize{
		Row: uint16(height),
		Col: uint16(width),
	}

	syscall.Syscall(syscall.SYS_IOCTL, pty.Fd(), uintptr(syscall.TIOCSWINSZ), uintptr(unsafe.Pointer(ws)))
}

// HandleKey processes keyboard input
func (tv *TerminalViewer) HandleKey(ev *tcell.EventKey) bool {
	if !tv.running {
		return false
	}

	// Convert tcell key events to terminal input
	data := tv.keyToBytes(ev)
	if len(data) > 0 {
		tv.pty.Write(data)
		return true
	}
	return false
}

func (tv *TerminalViewer) keyToBytes(ev *tcell.EventKey) []byte {
	// Comprehensive key mapping for terminal applications like htop
	switch ev.Key() {
	case tcell.KeyEnter:
		return []byte{'\r'}
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		return []byte{'\x7f'} // DEL character, preferred by most terminals
	case tcell.KeyTab:
		return []byte{'\t'}
	case tcell.KeyEscape:
		return []byte{'\x1b'}

	// Arrow keys - using standard VT100 sequences
	case tcell.KeyUp:
		return []byte{'\x1b', '[', 'A'}
	case tcell.KeyDown:
		return []byte{'\x1b', '[', 'B'}
	case tcell.KeyRight:
		return []byte{'\x1b', '[', 'C'}
	case tcell.KeyLeft:
		return []byte{'\x1b', '[', 'D'}

	// Navigation keys
	case tcell.KeyHome:
		return []byte{'\x1b', '[', 'H'}
	case tcell.KeyEnd:
		return []byte{'\x1b', '[', 'F'}
	case tcell.KeyPgUp:
		return []byte{'\x1b', '[', '5', '~'}
	case tcell.KeyPgDn:
		return []byte{'\x1b', '[', '6', '~'}
	case tcell.KeyDelete:
		return []byte{'\x1b', '[', '3', '~'}
	case tcell.KeyInsert:
		return []byte{'\x1b', '[', '2', '~'}

	// Function keys - using VT100/VT220 sequences that htop expects
	case tcell.KeyF1:
		return []byte{'\x1b', 'O', 'P'}
	case tcell.KeyF2:
		return []byte{'\x1b', 'O', 'Q'}
	case tcell.KeyF3:
		return []byte{'\x1b', 'O', 'R'}
	case tcell.KeyF4:
		return []byte{'\x1b', 'O', 'S'}
	case tcell.KeyF5:
		return []byte{'\x1b', '[', '1', '5', '~'}
	case tcell.KeyF6:
		return []byte{'\x1b', '[', '1', '7', '~'}
	case tcell.KeyF7:
		return []byte{'\x1b', '[', '1', '8', '~'}
	case tcell.KeyF8:
		return []byte{'\x1b', '[', '1', '9', '~'}
	case tcell.KeyF9:
		return []byte{'\x1b', '[', '2', '0', '~'}
	case tcell.KeyF10:
		return []byte{'\x1b', '[', '2', '1', '~'}
	case tcell.KeyF11:
		return []byte{'\x1b', '[', '2', '3', '~'}
	case tcell.KeyF12:
		return []byte{'\x1b', '[', '2', '4', '~'}

	// Common Ctrl key combinations (excluding those already handled above)
	case tcell.KeyCtrlA:
		return []byte{'\x01'}
	case tcell.KeyCtrlB:
		return []byte{'\x02'}
	case tcell.KeyCtrlC:
		return []byte{'\x03'}
	case tcell.KeyCtrlD:
		return []byte{'\x04'}
	case tcell.KeyCtrlE:
		return []byte{'\x05'}
	case tcell.KeyCtrlF:
		return []byte{'\x06'}
	case tcell.KeyCtrlG:
		return []byte{'\x07'}
	// KeyCtrlH is Backspace - handled above
	// KeyCtrlI is Tab - handled above
	case tcell.KeyCtrlJ:
		return []byte{'\x0a'} // LF
	case tcell.KeyCtrlK:
		return []byte{'\x0b'}
	case tcell.KeyCtrlL:
		return []byte{'\x0c'}
	// KeyCtrlM is Enter - handled above
	case tcell.KeyCtrlN:
		return []byte{'\x0e'}
	case tcell.KeyCtrlO:
		return []byte{'\x0f'}
	case tcell.KeyCtrlP:
		return []byte{'\x10'}
	case tcell.KeyCtrlQ:
		return []byte{'\x11'}
	case tcell.KeyCtrlR:
		return []byte{'\x12'}
	case tcell.KeyCtrlS:
		return []byte{'\x13'}
	case tcell.KeyCtrlT:
		return []byte{'\x14'}
	case tcell.KeyCtrlU:
		return []byte{'\x15'}
	case tcell.KeyCtrlV:
		return []byte{'\x16'}
	case tcell.KeyCtrlW:
		return []byte{'\x17'}
	case tcell.KeyCtrlX:
		return []byte{'\x18'}
	case tcell.KeyCtrlY:
		return []byte{'\x19'}
	case tcell.KeyCtrlZ:
		return []byte{'\x1a'}

	case tcell.KeyRune:
		// Handle regular characters
		if ev.Modifiers() == tcell.ModCtrl {
			// Handle Ctrl+key combinations for letters not covered above
			r := ev.Rune()
			if r >= 'a' && r <= 'z' {
				return []byte{byte(r - 'a' + 1)}
			}
			if r >= 'A' && r <= 'Z' {
				return []byte{byte(r - 'A' + 1)}
			}
		}
		// Handle Alt+key combinations
		if ev.Modifiers() == tcell.ModAlt {
			r := ev.Rune()
			// Send ESC followed by the character for Alt combinations
			return []byte{'\x1b', byte(r)}
		}
		// Regular character
		return []byte(string(ev.Rune()))
	}
	return nil
}

// Close cleans up resources
func (tv *TerminalViewer) Close() {
	tv.running = false
	if tv.cmd != nil && tv.cmd.Process != nil {
		tv.cmd.Process.Kill()
		tv.cmd.Wait()
	}
	if tv.pty != nil {
		tv.pty.Close()
	}
}

// NeedsDraw returns whether the viewer needs redrawing
func (tv *TerminalViewer) NeedsDraw() bool {
	return tv.running // Terminal always needs redraw while running
}

// SetNeedsDraw marks the viewer as needing redraw
func (tv *TerminalViewer) SetNeedsDraw(need bool) {
	// No-op for terminal - it always needs draw while running
}

// CanScroll returns whether this viewer supports scrolling
func (tv *TerminalViewer) CanScroll() bool {
	// Terminal viewers don't support manual scrolling in this implementation
	// The terminal handles its own scrollback
	return false
}

// GetScrollInfo returns scroll position info
func (tv *TerminalViewer) GetScrollInfo() (currentLine, totalLines int) {
	return 0, 0
}

// Scroll moves the view by the specified lines
func (tv *TerminalViewer) Scroll(lines int) {
	// Not implemented for terminal viewer
}

// NewBimViewer creates a terminal that runs bim with the specified file
func NewBimViewer(filename string) (*TerminalViewer, error) {
	// Create command to run bim
	var cmd *exec.Cmd
	if filename != "" {
		cmd = exec.Command("bim", filename)
	} else {
		cmd = exec.Command("bim")
	}
	cmd.Env = os.Environ()

	// Start with PTY
	ptyFile, err := pty.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("failed to start bim: %v", err)
	}

	// Create VT10x terminal
	terminal := vt10x.New(vt10x.WithSize(80, 24))

	tv := &TerminalViewer{
		title:    fmt.Sprintf("bim: %s", filename),
		cmd:      cmd,
		pty:      ptyFile,
		terminal: terminal,
		running:  true,
		width:    80,
		height:   24,
	}

	go tv.readLoop()
	return tv, nil
}
