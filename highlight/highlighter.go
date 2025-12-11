// Package highlight provides syntax highlighting for text editors.
package highlight

import (
	"path/filepath"
	"strings"

	"github.com/gdamore/tcell/v2"
)

// TokenType represents different types of syntax elements
type TokenType int

const (
	TokenPlain TokenType = iota
	TokenKeyword
	TokenKind
	TokenString
	TokenNumber
	TokenComment
	TokenFunction
	TokenOperator
	TokenPunctuation
	TokenLabel
	TokenRegister
	TokenDirective
	TokenVariable
	TokenConstant
)

// Token represents a highlighted piece of text
type Token struct {
	Text  string
	Kind  TokenType
	Style tcell.Style
}

// State preserves context between lines for multi-line constructs
type State struct {
	InMultilineComment bool
	InMultilineString  bool
	StringDelimiter    rune
	IndentLevel        int
	Custom             map[string]interface{}
}

// NewState creates a new highlighting state
func NewState() *State {
	return &State{
		Custom: make(map[string]interface{}),
	}
}

// Clone creates a deep copy of the state
func (s *State) Clone() *State {
	newState := &State{
		InMultilineComment: s.InMultilineComment,
		InMultilineString:  s.InMultilineString,
		StringDelimiter:    s.StringDelimiter,
		IndentLevel:        s.IndentLevel,
		Custom:             make(map[string]interface{}),
	}

	for k, v := range s.Custom {
		newState.Custom[k] = v
	}

	return newState
}

// Language interface defines how a language performs syntax highlighting
type Language interface {
	Name() string
	Extensions() []string
	Highlight(line string, state *State) ([]Token, *State)
}

// ColorScheme defines colors for different token types
type ColorScheme struct {
	Name        string
	Keyword     tcell.Color
	Type        tcell.Color
	String      tcell.Color
	Number      tcell.Color
	Comment     tcell.Color
	Function    tcell.Color
	Operator    tcell.Color
	Punctuation tcell.Color
	Label       tcell.Color
	Register    tcell.Color
	Directive   tcell.Color
	Variable    tcell.Color
	Constant    tcell.Color
	Default     tcell.Color
}

// Highlighter manages syntax highlighting for a buffer
type Highlighter struct {
	language   Language
	scheme     ColorScheme
	cache      map[int][]Token
	lineStates map[int]*State
	enabled    bool
}

// NewHighlighter creates a new highlighter
func NewHighlighter(lang Language, scheme ColorScheme) *Highlighter {
	return &Highlighter{
		language:   lang,
		scheme:     scheme,
		cache:      make(map[int][]Token),
		lineStates: make(map[int]*State),
		enabled:    true,
	}
}

// HighlightLine highlights a single line, using cache if available
func (h *Highlighter) HighlightLine(lineNum int, lineContent string) []Token {
	if !h.enabled {
		return []Token{{Text: lineContent, Kind: TokenPlain, Style: h.getStyle(TokenPlain)}}
	}

	// Check cache
	if tokens, ok := h.cache[lineNum]; ok {
		return tokens
	}

	// Get state from previous line
	var state *State
	if lineNum > 0 {
		if prevState, ok := h.lineStates[lineNum-1]; ok {
			state = prevState.Clone()
		}
	}
	if state == nil {
		state = NewState()
	}

	// Highlight the line
	tokens, newState := h.language.Highlight(lineContent, state)

	// Apply color scheme
	for i := range tokens {
		tokens[i].Style = h.getStyle(tokens[i].Kind)
	}

	// Cache results
	h.cache[lineNum] = tokens
	h.lineStates[lineNum] = newState

	return tokens
}

// InvalidateCache invalidates the cache from a line onwards
func (h *Highlighter) InvalidateCache(startLine int) {
	if startLine < 0 {
		startLine = 0
	}

	for line := startLine; ; line++ {
		if _, ok := h.cache[line]; !ok {
			break
		}
		delete(h.cache, line)
		delete(h.lineStates, line)
	}
}

// InvalidateAll clears the entire cache
func (h *Highlighter) InvalidateAll() {
	h.cache = make(map[int][]Token)
	h.lineStates = make(map[int]*State)
}

// getStyle returns the style for a token type based on color scheme
func (h *Highlighter) getStyle(tokenType TokenType) tcell.Style {
	style := tcell.StyleDefault

	switch tokenType {
	case TokenKeyword:
		style = style.Foreground(h.scheme.Keyword)
	case TokenKind:
		style = style.Foreground(h.scheme.Type)
	case TokenString:
		style = style.Foreground(h.scheme.String)
	case TokenNumber:
		style = style.Foreground(h.scheme.Number)
	case TokenComment:
		style = style.Foreground(h.scheme.Comment)
	case TokenFunction:
		style = style.Foreground(h.scheme.Function)
	case TokenOperator:
		style = style.Foreground(h.scheme.Operator)
	case TokenPunctuation:
		style = style.Foreground(h.scheme.Punctuation)
	case TokenLabel:
		style = style.Foreground(h.scheme.Label)
	case TokenRegister:
		style = style.Foreground(h.scheme.Register)
	case TokenDirective:
		style = style.Foreground(h.scheme.Directive)
	case TokenVariable:
		style = style.Foreground(h.scheme.Variable)
	case TokenConstant:
		style = style.Foreground(h.scheme.Constant)
	default:
		style = style.Foreground(h.scheme.Default)
	}

	return style
}

// SetColorScheme changes the color scheme
func (h *Highlighter) SetColorScheme(scheme ColorScheme) {
	h.scheme = scheme
	h.InvalidateAll()
}

// SetEnabled enables or disables highlighting
func (h *Highlighter) SetEnabled(enabled bool) {
	h.enabled = enabled
	if !enabled {
		h.InvalidateAll()
	}
}

// GetLanguage returns the current language
func (h *Highlighter) GetLanguage() Language {
	return h.language
}

// PlainTextLanguage provides no highlighting
type PlainTextLanguage struct{}

func (l *PlainTextLanguage) Name() string {
	return "Plain Text"
}

func (l *PlainTextLanguage) Extensions() []string {
	return []string{".txt", ""}
}

func (l *PlainTextLanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}
	return []Token{{Text: line, Kind: TokenPlain}}, state
}

// DetectLanguage determines the language based on filename
func DetectLanguage(filename string) Language {
	if filename == "" {
		return &PlainTextLanguage{}
	}

	ext := strings.ToLower(filepath.Ext(filename))
	base := strings.ToLower(filepath.Base(filename))

	// Special case for Dockerfile
	if base == "dockerfile" || strings.HasSuffix(base, ".dockerfile") {
		return &DockerfileLanguage{}
	}

	// Check all registered languages
	languages := []Language{
		// Core languages
		&GoLanguage{},
		&JSONLanguage{},
		&PythonLanguage{},
		&MarkdownLanguage{},
		&HTMLLanguage{},
		&XMLLanguage{},
		&Z80Assembly{},

		// Configuration & Data Formats
		&YAMLLanguage{},
		&TOMLLanguage{},
		&INILanguage{},
		&DockerfileLanguage{},

		// Scripting & Shell Languages
		&BashLanguage{},
		&PowerShellLanguage{},
		&LuaLanguage{},
		&PerlLanguage{},
		&RubyLanguage{},

		// Domain-Specific Languages
		&UALLanguage{},
	}

	for _, lang := range languages {
		for _, langExt := range lang.Extensions() {
			if ext == langExt {
				// Special case for assembly - try to detect flavor
				if strings.HasSuffix(ext, ".asm") || ext == ".s" || ext == ".S" {
					return DetectAssemblyFlavor(filename, base)
				}
				return lang
			}
		}
	}

	return &PlainTextLanguage{}
}

// DetectAssemblyFlavor tries to determine which assembly language
func DetectAssemblyFlavor(filename string, basename string) Language {
	name := strings.ToLower(filename)

	// Check for explicit extensions first
	ext := strings.ToLower(filepath.Ext(filename))
	if ext == ".z80" {
		return &Z80Assembly{}
	}

	// Check for hints in filename
	if strings.Contains(name, "z80") {
		return &Z80Assembly{}
	}
	if strings.Contains(name, "arm") || strings.Contains(name, "aarch") {
		return &ARMAssembly{}
	}
	if strings.Contains(name, "x86") || strings.Contains(name, "x64") ||
		strings.Contains(name, "i386") || strings.Contains(name, "amd64") ||
		strings.Contains(name, "i686") {
		return &X86Assembly{}
	}

	// For .S extension (uppercase), default to ARM (common convention)
	if filepath.Ext(filename) == ".S" {
		return &ARMAssembly{}
	}

	// Default to x86 if ambiguous
	return &X86Assembly{}
}

// SHARED HELPER FUNCTIONS - Available to all language implementations

// Contains checks if word is in a list
func Contains(list []string, word string) bool {
	for _, item := range list {
		if item == word {
			return true
		}
	}
	return false
}

// IsHexDigit checks if character is hex digit
func IsHexDigit(ch rune) bool {
	return (ch >= '0' && ch <= '9') ||
		(ch >= 'a' && ch <= 'f') ||
		(ch >= 'A' && ch <= 'F')
}

// IsOperator checks if character is an operator
func IsOperator(ch rune) bool {
	operators := "+-*/%=<>!&|^~"
	return strings.ContainsRune(operators, ch)
}

// IsPunctuation checks if character is punctuation
func IsPunctuation(ch rune) bool {
	punctuation := "{}[]().,;:"
	return strings.ContainsRune(punctuation, ch)
}

// IsAlphaNum checks if character is alphanumeric or underscore
func IsAlphaNum(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9') ||
		ch == '_'
}
