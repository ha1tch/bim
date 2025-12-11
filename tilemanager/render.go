package tilemanager

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
)

// Draw renders all panes and overlays
func (m *Manager) Draw() {
	m.screen.Clear()

	// Draw each pane
	for i, pane := range m.panes {
		m.drawPane(pane, i == m.active)
	}

	// Draw debug window if enabled
	if m.showDebug {
		m.drawDebugWindow()
	}

	// Draw menu if in menu mode
	if m.mode == WindowModeMenu {
		m.drawMenu()
	}

	m.screen.Show()
}

// drawPane renders a single pane
func (m *Manager) drawPane(pane *Pane, active bool) {
	// Draw border
	borderStyle := tcell.StyleDefault.Foreground(tcell.ColorGray)
	if active {
		borderStyle = tcell.StyleDefault.Foreground(tcell.ColorBlue)
	}

	// Top border
	for x := pane.X; x < pane.X+pane.Width; x++ {
		if x == pane.X {
			m.screen.SetContent(x, pane.Y, '┌', nil, borderStyle)
		} else if x == pane.X+pane.Width-1 {
			m.screen.SetContent(x, pane.Y, '┐', nil, borderStyle)
		} else {
			m.screen.SetContent(x, pane.Y, '─', nil, borderStyle)
		}
	}

	// Bottom border
	for x := pane.X; x < pane.X+pane.Width; x++ {
		if x == pane.X {
			m.screen.SetContent(x, pane.Y+pane.Height-1, '└', nil, borderStyle)
		} else if x == pane.X+pane.Width-1 {
			m.screen.SetContent(x, pane.Y+pane.Height-1, '┘', nil, borderStyle)
		} else {
			m.screen.SetContent(x, pane.Y+pane.Height-1, '─', nil, borderStyle)
		}
	}

	// Side borders
	for y := pane.Y + 1; y < pane.Y+pane.Height-1; y++ {
		m.screen.SetContent(pane.X, y, '│', nil, borderStyle)
		m.screen.SetContent(pane.X+pane.Width-1, y, '│', nil, borderStyle)
	}

	// Title bar
	title := fmt.Sprintf(" %d: ", pane.ID)
	if pane.Viewer != nil {
		title += pane.Viewer.Title()
	}
	if len(title) > pane.Width-4 {
		title = title[:pane.Width-4]
	}

	titleStyle := tcell.StyleDefault
	if active {
		titleStyle = titleStyle.Background(tcell.ColorBlue).Foreground(tcell.ColorWhite)
	} else {
		titleStyle = titleStyle.Background(tcell.ColorDarkGray).Foreground(tcell.ColorWhite)
	}

	x := pane.X + 2
	for _, ch := range title {
		if x < pane.X+pane.Width-2 {
			m.screen.SetContent(x, pane.Y, ch, nil, titleStyle)
			x++
		}
	}

	// Fill remaining title bar
	for ; x < pane.X+pane.Width-2; x++ {
		m.screen.SetContent(x, pane.Y, ' ', nil, titleStyle)
	}

	// Draw content
	if pane.Viewer != nil {
		contentX := pane.X + 1
		contentY := pane.Y + 1
		contentWidth := pane.Width - 2
		contentHeight := pane.Height - 2

		if contentWidth > 0 && contentHeight > 0 {
			pane.Viewer.Draw(m.screen, contentX, contentY, contentWidth, contentHeight)
		}
	}
}

// drawDebugWindow renders the debug overlay
func (m *Manager) drawDebugWindow() {
	// Position in top-right corner
	width := 50
	height := len(m.debugMessages) + 4
	if height > m.height/2 {
		height = m.height / 2
	}

	x := m.width - width - 2
	y := 2

	// Background
	bgStyle := tcell.StyleDefault.Background(tcell.ColorDarkGray)
	for dy := 0; dy < height; dy++ {
		for dx := 0; dx < width; dx++ {
			m.screen.SetContent(x+dx, y+dy, ' ', nil, bgStyle)
		}
	}

	// Border
	borderStyle := tcell.StyleDefault.Foreground(tcell.ColorYellow)
	for dx := 0; dx < width; dx++ {
		m.screen.SetContent(x+dx, y, '─', nil, borderStyle)
		m.screen.SetContent(x+dx, y+height-1, '─', nil, borderStyle)
	}
	for dy := 0; dy < height; dy++ {
		m.screen.SetContent(x, y+dy, '│', nil, borderStyle)
		m.screen.SetContent(x+width-1, y+dy, '│', nil, borderStyle)
	}
	m.screen.SetContent(x, y, '┌', nil, borderStyle)
	m.screen.SetContent(x+width-1, y, '┐', nil, borderStyle)
	m.screen.SetContent(x, y+height-1, '└', nil, borderStyle)
	m.screen.SetContent(x+width-1, y+height-1, '┘', nil, borderStyle)

	// Title
	title := " Debug "
	titleX := x + (width-len(title))/2
	for i, ch := range title {
		m.screen.SetContent(titleX+i, y, ch, nil, tcell.StyleDefault.Foreground(tcell.ColorYellow))
	}

	// Pane info
	infoY := y + 1
	active := m.ActivePane()
	if active != nil {
		info := fmt.Sprintf("Active: %d (%d,%d %dx%d)", active.ID, active.X, active.Y, active.Width, active.Height)
		for i, ch := range info {
			if x+2+i < x+width-2 {
				m.screen.SetContent(x+2+i, infoY, ch, nil, tcell.StyleDefault)
			}
		}
	}

	// Messages
	msgY := infoY + 2
	for i, msg := range m.debugMessages {
		if msgY+i >= y+height-1 {
			break
		}
		line := msg.Message
		if len(line) > width-4 {
			line = line[:width-4]
		}
		for j, ch := range line {
			m.screen.SetContent(x+2+j, msgY+i, ch, nil, tcell.StyleDefault.Foreground(tcell.ColorGray))
		}
	}
}

// drawMenu renders the command menu overlay
func (m *Manager) drawMenu() {
	menuItems := []string{
		"v - Split vertical",
		"s - Split horizontal",
		"t - New terminal",
		"e - New editor (native)",
		"E - Split + editor",
		"b - Bim subprocess",
		"h/←  - Navigate left",
		"j/↓  - Navigate down",
		"k/↑  - Navigate up",
		"l/→  - Navigate right",
		"c - Close pane",
		"w - Toggle debug",
		"Esc - Cancel",
	}

	width := 27
	height := len(menuItems) + 2

	// Center the menu
	x := (m.width - width) / 2
	y := (m.height - height) / 2

	// Background
	bgStyle := tcell.StyleDefault.Background(tcell.ColorNavy)
	for dy := 0; dy < height; dy++ {
		for dx := 0; dx < width; dx++ {
			m.screen.SetContent(x+dx, y+dy, ' ', nil, bgStyle)
		}
	}

	// Border
	borderStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorNavy)
	for dx := 0; dx < width; dx++ {
		m.screen.SetContent(x+dx, y, '─', nil, borderStyle)
		m.screen.SetContent(x+dx, y+height-1, '─', nil, borderStyle)
	}
	for dy := 0; dy < height; dy++ {
		m.screen.SetContent(x, y+dy, '│', nil, borderStyle)
		m.screen.SetContent(x+width-1, y+dy, '│', nil, borderStyle)
	}
	m.screen.SetContent(x, y, '┌', nil, borderStyle)
	m.screen.SetContent(x+width-1, y, '┐', nil, borderStyle)
	m.screen.SetContent(x, y+height-1, '└', nil, borderStyle)
	m.screen.SetContent(x+width-1, y+height-1, '┘', nil, borderStyle)

	// Menu items
	for i, item := range menuItems {
		itemStyle := tcell.StyleDefault.Background(tcell.ColorNavy)
		// Highlight the key
		for j, ch := range item {
			style := itemStyle
			if j == 0 && ch >= 'A' && ch <= 'z' {
				style = style.Foreground(tcell.ColorYellow)
			}
			if x+2+j < x+width-1 {
				m.screen.SetContent(x+2+j, y+1+i, ch, nil, style)
			}
		}
	}
}

// Refresh forces a screen sync
func (m *Manager) Refresh() {
	m.screen.Sync()
}
