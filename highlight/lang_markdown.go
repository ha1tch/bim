package highlight

import (
	"strings"
	"unicode"
)

// MarkdownLanguage provides syntax highlighting for Markdown
type MarkdownLanguage struct{}

func (l *MarkdownLanguage) Name() string {
	return "Markdown"
}

func (l *MarkdownLanguage) Extensions() []string {
	return []string{".md", ".markdown"}
}

func (l *MarkdownLanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	tokens := []Token{}
	trimmed := strings.TrimLeft(line, " \t")

	// Handle code blocks (safe type assertion)
	if inBlock, ok := state.Custom["inCodeBlock"].(bool); ok && inBlock {
		if strings.HasPrefix(trimmed, "```") {
			tokens = append(tokens, Token{Text: line, Kind: TokenDirective})
			state.Custom["inCodeBlock"] = false
			return tokens, state
		}
		// Inside code block
		return []Token{{Text: line, Kind: TokenString}}, state
	}

	if strings.HasPrefix(trimmed, "```") {
		tokens = append(tokens, Token{Text: line, Kind: TokenDirective})
		state.Custom["inCodeBlock"] = true
		return tokens, state
	}

	// Headers
	if strings.HasPrefix(trimmed, "#") {
		return []Token{{Text: line, Kind: TokenKeyword}}, state
	}

	// Process inline formatting
	i := 0
	runes := []rune(line)

	for i < len(runes) {
		ch := runes[i]

		// Code (backticks)
		if ch == '`' {
			j := i + 1
			for j < len(runes) && runes[j] != '`' {
				j++
			}
			if j < len(runes) {
				j++ // Include closing backtick
				tokens = append(tokens, Token{
					Text: string(runes[i:j]),
					Kind: TokenString,
				})
				i = j
				continue
			}
		}

		// Bold (**text**)
		if i < len(runes)-1 && ch == '*' && runes[i+1] == '*' {
			j := i + 2
			for j < len(runes)-1 {
				if runes[j] == '*' && runes[j+1] == '*' {
					break
				}
				j++
			}
			if j < len(runes)-1 {
				j += 2
				tokens = append(tokens, Token{
					Text: string(runes[i:j]),
					Kind: TokenKeyword,
				})
				i = j
				continue
			}
		}

		// Italic (*text* or _text_)
		if ch == '*' || ch == '_' {
			j := i + 1
			for j < len(runes) && runes[j] != ch {
				j++
			}
			if j < len(runes) {
				j++
				tokens = append(tokens, Token{
					Text: string(runes[i:j]),
					Kind: TokenComment,
				})
				i = j
				continue
			}
		}

		// Links [text](url)
		if ch == '[' {
			j := i + 1
			for j < len(runes) && runes[j] != ']' {
				j++
			}
			if j < len(runes) && j+1 < len(runes) && runes[j+1] == '(' {
				// Find closing paren
				k := j + 2
				for k < len(runes) && runes[k] != ')' {
					k++
				}
				if k < len(runes) {
					k++
					tokens = append(tokens, Token{
						Text: string(runes[i:k]),
						Kind: TokenFunction,
					})
					i = k
					continue
				}
			}
		}

		// Lists
		if i == 0 || unicode.IsSpace(runes[i-1]) {
			if ch == '-' || ch == '*' || ch == '+' {
				if i+1 < len(runes) && unicode.IsSpace(runes[i+1]) {
					tokens = append(tokens, Token{Text: string(ch), Kind: TokenOperator})
					i++
					continue
				}
			}
			// Numbered lists
			if unicode.IsDigit(ch) {
				j := i
				for j < len(runes) && unicode.IsDigit(runes[j]) {
					j++
				}
				if j < len(runes) && runes[j] == '.' {
					tokens = append(tokens, Token{
						Text: string(runes[i : j+1]),
						Kind: TokenOperator,
					})
					i = j + 1
					continue
				}
			}
		}

		// Default
		tokens = append(tokens, Token{Text: string(ch), Kind: TokenPlain})
		i++
	}

	return tokens, state
}
