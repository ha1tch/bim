// Package editor provides a vim-like modal text editor.
package editor

import (
	"io/ioutil"
	"path/filepath"
	"strings"
)

// Buffer represents the text content being edited
type Buffer struct {
	lines    []string
	filename string
	name     string // Display name for the buffer
	modified bool
}

// NewBuffer creates a new empty buffer
func NewBuffer() *Buffer {
	return &Buffer{
		lines:    []string{""},
		name:     "[No Name]",
		modified: false,
	}
}

// GetDisplayName returns the name to display for this buffer
func (b *Buffer) GetDisplayName() string {
	if b.filename != "" {
		return filepath.Base(b.filename)
	}
	return b.name
}

// GetFilename returns the buffer's filename
func (b *Buffer) GetFilename() string {
	return b.filename
}

// SetFilename sets the buffer's filename
func (b *Buffer) SetFilename(filename string) {
	b.filename = filename
	b.name = filepath.Base(filename)
}

// IsModified returns whether the buffer has been modified
func (b *Buffer) IsModified() bool {
	return b.modified
}

// SetModified sets the modified flag
func (b *Buffer) SetModified(modified bool) {
	b.modified = modified
}

// LoadFromFile loads content from a file
func (b *Buffer) LoadFromFile(filename string) error {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return err
	}

	b.filename = filename
	b.name = filepath.Base(filename)
	content := string(data)

	if content == "" {
		b.lines = []string{""}
	} else {
		b.lines = strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	}

	b.modified = false
	return nil
}

// SaveToFile saves the buffer content to a file
func (b *Buffer) SaveToFile(filename string) error {
	if filename != "" {
		b.filename = filename
		b.name = filepath.Base(filename)
	}

	content := strings.Join(b.lines, "\n")
	err := ioutil.WriteFile(b.filename, []byte(content), 0644)
	if err != nil {
		return err
	}

	b.modified = false
	return nil
}

// InsertChar inserts a character at the given position
func (b *Buffer) InsertChar(line, col int, ch rune) {
	if line >= len(b.lines) {
		return
	}

	lineContent := []rune(b.lines[line])
	if col > len(lineContent) {
		col = len(lineContent)
	}

	newLine := make([]rune, len(lineContent)+1)
	copy(newLine, lineContent[:col])
	newLine[col] = ch
	copy(newLine[col+1:], lineContent[col:])

	b.lines[line] = string(newLine)
	b.modified = true
}

// DeleteChar deletes a character at the given position
func (b *Buffer) DeleteChar(line, col int) {
	if line >= len(b.lines) {
		return
	}

	lineContent := []rune(b.lines[line])
	if col >= len(lineContent) {
		return
	}

	newLine := make([]rune, len(lineContent)-1)
	copy(newLine, lineContent[:col])
	copy(newLine[col:], lineContent[col+1:])

	b.lines[line] = string(newLine)
	b.modified = true
}

// Backspace deletes the character before the cursor
func (b *Buffer) Backspace(line, col int) (newLine, newCol int) {
	if col > 0 {
		b.DeleteChar(line, col-1)
		return line, col - 1
	} else if line > 0 {
		// Join with previous line
		prevLineLen := len([]rune(b.lines[line-1]))
		b.lines[line-1] += b.lines[line]
		b.lines = append(b.lines[:line], b.lines[line+1:]...)
		b.modified = true
		return line - 1, prevLineLen
	}
	return line, col
}

// InsertNewLine inserts a new line at the given position
func (b *Buffer) InsertNewLine(line, col int) {
	if line >= len(b.lines) {
		b.lines = append(b.lines, "")
		b.modified = true
		return
	}

	lineContent := []rune(b.lines[line])
	if col > len(lineContent) {
		col = len(lineContent)
	}

	// Split the line at cursor position
	newLine := string(lineContent[col:])
	b.lines[line] = string(lineContent[:col])

	// Insert the new line
	b.lines = append(b.lines[:line+1], append([]string{newLine}, b.lines[line+1:]...)...)
	b.modified = true
}

// GetLine returns the content of a line
func (b *Buffer) GetLine(line int) string {
	if line < 0 || line >= len(b.lines) {
		return ""
	}
	return b.lines[line]
}

// SetLine sets the content of a line
func (b *Buffer) SetLine(line int, content string) {
	if line >= 0 && line < len(b.lines) {
		b.lines[line] = content
		b.modified = true
	}
}

// LineCount returns the number of lines
func (b *Buffer) LineCount() int {
	return len(b.lines)
}

// GetLines returns a copy of all lines
func (b *Buffer) GetLines() []string {
	result := make([]string, len(b.lines))
	copy(result, b.lines)
	return result
}

// SetLines replaces all lines
func (b *Buffer) SetLines(lines []string) {
	b.lines = make([]string, len(lines))
	copy(b.lines, lines)
	b.modified = true
}

// DeleteLine removes a line at the given index
func (b *Buffer) DeleteLine(line int) {
	if line >= 0 && line < len(b.lines) {
		if len(b.lines) > 1 {
			b.lines = append(b.lines[:line], b.lines[line+1:]...)
		} else {
			b.lines[0] = ""
		}
		b.modified = true
	}
}

// InsertLine inserts a new line at the given index
func (b *Buffer) InsertLine(line int, content string) {
	if line < 0 {
		line = 0
	}
	if line > len(b.lines) {
		line = len(b.lines)
	}

	b.lines = append(b.lines[:line], append([]string{content}, b.lines[line:]...)...)
	b.modified = true
}
