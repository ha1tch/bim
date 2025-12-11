package highlight

import (
	"strings"
	"unicode"
)

// HTMLLanguage provides syntax highlighting for HTML
type HTMLLanguage struct{}

func (l *HTMLLanguage) Name() string {
	return "HTML"
}

func (l *HTMLLanguage) Extensions() []string {
	return []string{".html", ".htm"}
}

func (l *HTMLLanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	tokens := []Token{}
	i := 0
	runes := []rune(line)

	// Handle multi-line comment
	if state.InMultilineComment {
		endIdx := strings.Index(line, "-->")
		if endIdx >= 0 {
			tokens = append(tokens, Token{
				Text: line[:endIdx+3],
				Kind: TokenComment,
			})
			state.InMultilineComment = false
			restTokens, _ := l.Highlight(line[endIdx+3:], state)
			tokens = append(tokens, restTokens...)
			return tokens, state
		} else {
			return []Token{{Text: line, Kind: TokenComment}}, state
		}
	}

	for i < len(runes) {
		ch := runes[i]

		// Comment start
		if i <= len(runes)-4 && string(runes[i:i+4]) == "<!--" {
			endIdx := strings.Index(string(runes[i+4:]), "-->")
			if endIdx >= 0 {
				commentText := string(runes[i : i+4+endIdx+3])
				tokens = append(tokens, Token{Text: commentText, Kind: TokenComment})
				i += 4 + endIdx + 3
			} else {
				tokens = append(tokens, Token{Text: string(runes[i:]), Kind: TokenComment})
				state.InMultilineComment = true
				break
			}
			continue
		}

		// Tags
		if ch == '<' {
			j := i + 1

			// Tag name
			for j < len(runes) && !unicode.IsSpace(runes[j]) && runes[j] != '>' && runes[j] != '/' {
				j++
			}

			tagName := string(runes[i:j])
			tokens = append(tokens, Token{Text: tagName, Kind: TokenKeyword})
			i = j

			// Attributes
			for i < len(runes) && runes[i] != '>' {
				if unicode.IsSpace(runes[i]) {
					tokens = append(tokens, Token{Text: string(runes[i]), Kind: TokenPlain})
					i++
					continue
				}

				// Attribute name
				j := i
				for j < len(runes) && !unicode.IsSpace(runes[j]) && runes[j] != '=' && runes[j] != '>' {
					j++
				}

				if j > i {
					tokens = append(tokens, Token{
						Text: string(runes[i:j]),
						Kind: TokenKind,
					})
					i = j
				}

				// Skip spaces and equals
				for i < len(runes) && (unicode.IsSpace(runes[i]) || runes[i] == '=') {
					tokens = append(tokens, Token{Text: string(runes[i]), Kind: TokenPlain})
					i++
				}

				// Attribute value (quoted)
				if i < len(runes) && (runes[i] == '"' || runes[i] == '\'') {
					delimiter := runes[i]
					j := i + 1
					for j < len(runes) && runes[j] != delimiter {
						j++
					}
					if j < len(runes) {
						j++
					}
					tokens = append(tokens, Token{
						Text: string(runes[i:j]),
						Kind: TokenString,
					})
					i = j
				}
			}

			// Closing >
			if i < len(runes) && runes[i] == '>' {
				tokens = append(tokens, Token{Text: ">", Kind: TokenKeyword})
				i++
			}
			continue
		}

		// Default - text content
		tokens = append(tokens, Token{Text: string(ch), Kind: TokenPlain})
		i++
	}

	return tokens, state
}

// XMLLanguage provides syntax highlighting for XML (similar to HTML)
type XMLLanguage struct {
	html HTMLLanguage
}

func (l *XMLLanguage) Name() string {
	return "XML"
}

func (l *XMLLanguage) Extensions() []string {
	return []string{".xml"}
}

func (l *XMLLanguage) Highlight(line string, state *State) ([]Token, *State) {
	// XML highlighting is very similar to HTML
	return l.html.Highlight(line, state)
}
