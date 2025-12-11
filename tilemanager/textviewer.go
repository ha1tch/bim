package tilemanager

import (
	"strings"

	"github.com/gdamore/tcell/v2"
)

// TextViewer displays scrollable text content
type TextViewer struct {
	title     string
	lines     []string
	scrollY   int
	needsDraw bool
}

// NewTextViewer creates a new text viewer
func NewTextViewer(title, content string) *TextViewer {
	lines := strings.Split(content, "\n")
	return &TextViewer{
		title:     title,
		lines:     lines,
		scrollY:   0,
		needsDraw: true,
	}
}

// Title returns the viewer title
func (v *TextViewer) Title() string {
	return v.title
}

// Draw renders the text content
func (v *TextViewer) Draw(screen tcell.Screen, x, y, width, height int) {
	style := tcell.StyleDefault

	for row := 0; row < height; row++ {
		lineIdx := v.scrollY + row
		if lineIdx >= len(v.lines) {
			break
		}

		line := v.lines[lineIdx]
		runes := []rune(line)

		for col := 0; col < width; col++ {
			ch := ' '
			if col < len(runes) {
				ch = runes[col]
			}
			screen.SetContent(x+col, y+row, ch, nil, style)
		}
	}

	// Draw scrollbar if content exceeds height
	if len(v.lines) > height {
		v.drawScrollbar(screen, x+width-1, y, height)
	}

	v.needsDraw = false
}

// drawScrollbar renders a simple scrollbar
func (v *TextViewer) drawScrollbar(screen tcell.Screen, x, y, height int) {
	if len(v.lines) == 0 {
		return
	}

	// Calculate thumb position and size
	viewRatio := float64(height) / float64(len(v.lines))
	thumbHeight := int(float64(height) * viewRatio)
	if thumbHeight < 1 {
		thumbHeight = 1
	}

	scrollRatio := float64(v.scrollY) / float64(len(v.lines)-height)
	thumbPos := int(float64(height-thumbHeight) * scrollRatio)

	// Draw track
	trackStyle := tcell.StyleDefault.Foreground(tcell.ColorDarkGray)
	for row := 0; row < height; row++ {
		screen.SetContent(x, y+row, '│', nil, trackStyle)
	}

	// Draw thumb
	thumbStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite)
	for row := thumbPos; row < thumbPos+thumbHeight && row < height; row++ {
		screen.SetContent(x, y+row, '█', nil, thumbStyle)
	}
}

// HandleKey processes keyboard input
func (v *TextViewer) HandleKey(ev *tcell.EventKey) bool {
	switch ev.Key() {
	case tcell.KeyUp:
		if v.scrollY > 0 {
			v.scrollY--
			v.needsDraw = true
		}
		return true
	case tcell.KeyDown:
		if v.scrollY < len(v.lines)-1 {
			v.scrollY++
			v.needsDraw = true
		}
		return true
	case tcell.KeyPgUp:
		v.scrollY -= 10
		if v.scrollY < 0 {
			v.scrollY = 0
		}
		v.needsDraw = true
		return true
	case tcell.KeyPgDn:
		v.scrollY += 10
		if v.scrollY >= len(v.lines) {
			v.scrollY = len(v.lines) - 1
		}
		if v.scrollY < 0 {
			v.scrollY = 0
		}
		v.needsDraw = true
		return true
	case tcell.KeyHome:
		v.scrollY = 0
		v.needsDraw = true
		return true
	case tcell.KeyEnd:
		v.scrollY = len(v.lines) - 1
		if v.scrollY < 0 {
			v.scrollY = 0
		}
		v.needsDraw = true
		return true
	case tcell.KeyRune:
		switch ev.Rune() {
		case 'j':
			if v.scrollY < len(v.lines)-1 {
				v.scrollY++
				v.needsDraw = true
			}
			return true
		case 'k':
			if v.scrollY > 0 {
				v.scrollY--
				v.needsDraw = true
			}
			return true
		case 'g':
			v.scrollY = 0
			v.needsDraw = true
			return true
		case 'G':
			v.scrollY = len(v.lines) - 1
			if v.scrollY < 0 {
				v.scrollY = 0
			}
			v.needsDraw = true
			return true
		}
	}
	return false
}

// Close cleans up resources
func (v *TextViewer) Close() {
	// Nothing to clean up for text viewer
}

// NeedsDraw returns whether the viewer needs redrawing
func (v *TextViewer) NeedsDraw() bool {
	return v.needsDraw
}

// SetNeedsDraw marks the viewer as needing redraw
func (v *TextViewer) SetNeedsDraw(need bool) {
	v.needsDraw = need
}

// SetContent replaces the text content
func (v *TextViewer) SetContent(content string) {
	v.lines = strings.Split(content, "\n")
	v.scrollY = 0
	v.needsDraw = true
}

// AppendLine adds a line to the content
func (v *TextViewer) AppendLine(line string) {
	v.lines = append(v.lines, line)
	v.needsDraw = true
}
