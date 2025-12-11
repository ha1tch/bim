package highlight

import (
	"strings"
	"unicode"
)

// YAMLLanguage provides syntax highlighting for YAML
type YAMLLanguage struct{}

func (l *YAMLLanguage) Name() string {
	return "YAML"
}

func (l *YAMLLanguage) Extensions() []string {
	return []string{".yml", ".yaml"}
}

func (l *YAMLLanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	tokens := []Token{}
	i := 0
	runes := []rune(line)

	for i < len(runes) {
		ch := runes[i]

		// Skip whitespace (preserve for indentation)
		if unicode.IsSpace(ch) {
			tokens = append(tokens, Token{Text: string(ch), Kind: TokenPlain})
			i++
			continue
		}

		// Comments
		if ch == '#' {
			tokens = append(tokens, Token{
				Text: string(runes[i:]),
				Kind: TokenComment,
			})
			break
		}

		// Document separators (---, ...)
		if i == 0 && len(runes) >= 3 {
			if string(runes[0:3]) == "---" || string(runes[0:3]) == "..." {
				tokens = append(tokens, Token{
					Text: string(runes[0:3]),
					Kind: TokenDirective,
				})
				i = 3
				continue
			}
		}

		// List items (-)
		if ch == '-' && (i == 0 || unicode.IsSpace(runes[i-1])) {
			if i+1 < len(runes) && unicode.IsSpace(runes[i+1]) {
				tokens = append(tokens, Token{Text: "-", Kind: TokenOperator})
				i++
				continue
			}
		}

		// Quoted strings
		if ch == '"' || ch == '\'' {
			delimiter := ch
			j := i + 1
			escaped := false

			for j < len(runes) {
				if runes[j] == '\\' && !escaped {
					escaped = true
					j++
					if j >= len(runes) {
						break
					}
					continue
				}
				if runes[j] == delimiter && !escaped {
					break
				}
				escaped = false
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
			continue
		}

		// Keys (identifier followed by colon)
		if unicode.IsLetter(ch) || ch == '_' {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_' || runes[j] == '-') {
				j++
			}

			// Skip whitespace after key
			k := j
			for k < len(runes) && unicode.IsSpace(runes[k]) {
				k++
			}

			word := string(runes[i:j])
			var tokenType TokenType

			// Check if it's a key (followed by colon)
			if k < len(runes) && runes[k] == ':' {
				tokenType = TokenFunction // Use function color for keys
			} else {
				// Check for special YAML values
				specialValues := []string{"true", "false", "yes", "no", "on", "off", "null", "~"}
				if Contains(specialValues, strings.ToLower(word)) {
					tokenType = TokenConstant
				} else {
					tokenType = TokenPlain
				}
			}

			tokens = append(tokens, Token{Text: word, Kind: tokenType})
			i = j
			continue
		}

		// Numbers
		if unicode.IsDigit(ch) || (ch == '-' && i+1 < len(runes) && unicode.IsDigit(runes[i+1])) {
			j := i
			if ch == '-' {
				j++
			}

			// Integer part
			for j < len(runes) && unicode.IsDigit(runes[j]) {
				j++
			}

			// Decimal part
			if j < len(runes) && runes[j] == '.' {
				j++
				for j < len(runes) && unicode.IsDigit(runes[j]) {
					j++
				}
			}

			// Exponential part
			if j < len(runes) && (runes[j] == 'e' || runes[j] == 'E') {
				j++
				if j < len(runes) && (runes[j] == '+' || runes[j] == '-') {
					j++
				}
				for j < len(runes) && unicode.IsDigit(runes[j]) {
					j++
				}
			}

			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenNumber,
			})
			i = j
			continue
		}

		// Special characters
		if ch == ':' || ch == '[' || ch == ']' || ch == '{' || ch == '}' || ch == ',' {
			tokens = append(tokens, Token{Text: string(ch), Kind: TokenPunctuation})
			i++
			continue
		}

		// Multi-line string indicators
		if ch == '|' || ch == '>' {
			tokens = append(tokens, Token{Text: string(ch), Kind: TokenOperator})
			i++
			continue
		}

		// Default
		tokens = append(tokens, Token{Text: string(ch), Kind: TokenPlain})
		i++
	}

	return tokens, state
}
