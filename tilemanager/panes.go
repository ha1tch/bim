package tilemanager

import (
	"fmt"
)

// SplitPane splits the active pane in the given direction
func (m *Manager) SplitPane(direction SplitDirection, viewer Viewer) *Pane {
	if len(m.panes) == 0 {
		return m.AddPane(viewer)
	}

	active := m.ActivePane()
	if active == nil {
		return nil
	}

	newPane := &Pane{
		ID:     m.nextID,
		Viewer: viewer,
	}
	m.nextID++

	if direction == SplitVertical {
		// Split vertically (side by side)
		newWidth := active.CanonicalWidth / 2

		// Check minimum size
		if (newWidth * m.width / 1000) < MinPaneWidth {
			m.AddDebugMessage("Cannot split: pane too narrow")
			return nil
		}

		// Shrink active pane
		active.CanonicalWidth = newWidth

		// Position new pane to the right
		newPane.CanonicalX = active.CanonicalX + newWidth
		newPane.CanonicalY = active.CanonicalY
		newPane.CanonicalWidth = newWidth
		newPane.CanonicalHeight = active.CanonicalHeight
	} else {
		// Split horizontally (top/bottom)
		newHeight := active.CanonicalHeight / 2

		// Check minimum size
		if (newHeight * m.height / 1000) < MinPaneHeight {
			m.AddDebugMessage("Cannot split: pane too short")
			return nil
		}

		// Shrink active pane
		active.CanonicalHeight = newHeight

		// Position new pane below
		newPane.CanonicalX = active.CanonicalX
		newPane.CanonicalY = active.CanonicalY + newHeight
		newPane.CanonicalWidth = active.CanonicalWidth
		newPane.CanonicalHeight = newHeight
	}

	m.panes = append(m.panes, newPane)
	m.active = len(m.panes) - 1
	m.updateLayout()

	m.AddDebugMessage(fmt.Sprintf("Split pane %d, created pane %d", active.ID, newPane.ID))
	return newPane
}

// ClosePane closes the active pane
func (m *Manager) ClosePane() {
	if len(m.panes) <= 1 {
		// Don't close last pane
		return
	}

	active := m.ActivePane()
	if active == nil {
		return
	}

	// Close the viewer
	if active.Viewer != nil {
		active.Viewer.Close()
	}

	// Find adjacent pane to expand into the freed space
	m.expandAdjacentPane(active)

	// Remove the pane
	m.panes = append(m.panes[:m.active], m.panes[m.active+1:]...)

	// Adjust active index
	if m.active >= len(m.panes) {
		m.active = len(m.panes) - 1
	}

	m.updateLayout()
	m.AddDebugMessage(fmt.Sprintf("Closed pane %d", active.ID))
}

// expandAdjacentPane expands an adjacent pane into the space of the closing pane
func (m *Manager) expandAdjacentPane(closing *Pane) {
	// Find the best adjacent pane to expand
	var best *Pane
	bestOverlap := 0

	for _, pane := range m.panes {
		if pane == closing {
			continue
		}

		// Check if horizontally adjacent (to the left or right)
		if pane.CanonicalY == closing.CanonicalY &&
			pane.CanonicalHeight == closing.CanonicalHeight {
			// Same row
			if pane.CanonicalX+pane.CanonicalWidth == closing.CanonicalX {
				// Pane is to the left
				best = pane
				bestOverlap = pane.CanonicalHeight
			} else if closing.CanonicalX+closing.CanonicalWidth == pane.CanonicalX {
				// Pane is to the right
				best = pane
				bestOverlap = pane.CanonicalHeight
			}
		}

		// Check if vertically adjacent (above or below)
		if pane.CanonicalX == closing.CanonicalX &&
			pane.CanonicalWidth == closing.CanonicalWidth {
			// Same column
			if pane.CanonicalY+pane.CanonicalHeight == closing.CanonicalY {
				// Pane is above
				overlap := pane.CanonicalWidth
				if overlap > bestOverlap {
					best = pane
					bestOverlap = overlap
				}
			} else if closing.CanonicalY+closing.CanonicalHeight == pane.CanonicalY {
				// Pane is below
				overlap := pane.CanonicalWidth
				if overlap > bestOverlap {
					best = pane
					bestOverlap = overlap
				}
			}
		}
	}

	if best == nil {
		// No adjacent pane found, try to find any pane
		for _, pane := range m.panes {
			if pane != closing {
				best = pane
				break
			}
		}
	}

	if best != nil {
		// Expand best pane to cover closing pane
		// Determine direction of expansion
		if best.CanonicalX+best.CanonicalWidth == closing.CanonicalX {
			// Expand right
			best.CanonicalWidth += closing.CanonicalWidth
		} else if closing.CanonicalX+closing.CanonicalWidth == best.CanonicalX {
			// Expand left
			best.CanonicalX = closing.CanonicalX
			best.CanonicalWidth += closing.CanonicalWidth
		} else if best.CanonicalY+best.CanonicalHeight == closing.CanonicalY {
			// Expand down
			best.CanonicalHeight += closing.CanonicalHeight
		} else if closing.CanonicalY+closing.CanonicalHeight == best.CanonicalY {
			// Expand up
			best.CanonicalY = closing.CanonicalY
			best.CanonicalHeight += closing.CanonicalHeight
		}
	}
}

// NavigateLeft moves focus to the pane on the left
func (m *Manager) NavigateLeft() {
	m.navigateToDirection(-1, 0)
}

// NavigateRight moves focus to the pane on the right
func (m *Manager) NavigateRight() {
	m.navigateToDirection(1, 0)
}

// NavigateUp moves focus to the pane above
func (m *Manager) NavigateUp() {
	m.navigateToDirection(0, -1)
}

// NavigateDown moves focus to the pane below
func (m *Manager) NavigateDown() {
	m.navigateToDirection(0, 1)
}

// navigateToDirection finds and focuses the pane in the given direction
func (m *Manager) navigateToDirection(dx, dy int) {
	if len(m.panes) <= 1 {
		return
	}

	active := m.ActivePane()
	if active == nil {
		return
	}

	// Calculate center of active pane
	centerX := active.X + active.Width/2
	centerY := active.Y + active.Height/2

	var best *Pane
	bestIdx := -1
	bestDist := -1

	for i, pane := range m.panes {
		if pane == active {
			continue
		}

		paneCenterX := pane.X + pane.Width/2
		paneCenterY := pane.Y + pane.Height/2

		// Check if pane is in the right direction
		inDirection := false
		if dx < 0 && paneCenterX < centerX {
			inDirection = true
		} else if dx > 0 && paneCenterX > centerX {
			inDirection = true
		} else if dy < 0 && paneCenterY < centerY {
			inDirection = true
		} else if dy > 0 && paneCenterY > centerY {
			inDirection = true
		}

		if !inDirection {
			continue
		}

		// Calculate distance
		distX := paneCenterX - centerX
		distY := paneCenterY - centerY
		if distX < 0 {
			distX = -distX
		}
		if distY < 0 {
			distY = -distY
		}

		// Weight the direction we're moving more
		var dist int
		if dx != 0 {
			dist = distX + distY*3
		} else {
			dist = distY + distX*3
		}

		if bestDist < 0 || dist < bestDist {
			best = pane
			bestIdx = i
			bestDist = dist
		}
	}

	if best != nil {
		m.active = bestIdx
		m.AddDebugMessage(fmt.Sprintf("Navigated to pane %d", best.ID))
	}
}

// NextPane cycles to the next pane
func (m *Manager) NextPane() {
	if len(m.panes) > 1 {
		m.active = (m.active + 1) % len(m.panes)
	}
}

// PrevPane cycles to the previous pane
func (m *Manager) PrevPane() {
	if len(m.panes) > 1 {
		m.active--
		if m.active < 0 {
			m.active = len(m.panes) - 1
		}
	}
}

// FocusPane focuses a specific pane by index
func (m *Manager) FocusPane(index int) {
	if index >= 0 && index < len(m.panes) {
		m.active = index
	}
}

// GetPaneByID returns a pane by its ID
func (m *Manager) GetPaneByID(id int) *Pane {
	for _, pane := range m.panes {
		if pane.ID == id {
			return pane
		}
	}
	return nil
}
