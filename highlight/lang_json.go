package highlight

import (
	"regexp"
	"strings"
)

// Pre-compile regexes at package level
var (
	jsonNumberRegex = regexp.MustCompile(`-?\d+\.?\d*([eE][+-]?\d+)?`)
)

// JSONLanguage provides syntax highlighting for JSON
type JSONLanguage struct{}

func (l *JSONLanguage) Name() string {
	return "JSON"
}

func (l *JSONLanguage) Extensions() []string {
	return []string{".json"}
}

func (l *JSONLanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	tokens := []Token{}
	remaining := line

	for len(remaining) > 0 {
		// Skip whitespace
		if remaining[0] == ' ' || remaining[0] == '\t' {
			tokens = append(tokens, Token{Text: string(remaining[0]), Kind: TokenPlain})
			remaining = remaining[1:]
			continue
		}

		matched := false

		// Check for keys (property names)
		if strings.HasPrefix(remaining, "\"") {
			colonIdx := strings.Index(remaining, ":")
			quoteEnd := strings.Index(remaining[1:], "\"")

			if colonIdx > 0 && quoteEnd > 0 && quoteEnd+1 < colonIdx {
				// This is a key
				keyText := remaining[:colonIdx+1]
				tokens = append(tokens, Token{Text: keyText, Kind: TokenFunction})
				remaining = remaining[colonIdx+1:]
				matched = true
			}
		}

		if !matched {
			// Check for strings (values)
			if strings.HasPrefix(remaining, "\"") {
				endQuote := strings.Index(remaining[1:], "\"")
				if endQuote >= 0 {
					stringText := remaining[:endQuote+2]
					tokens = append(tokens, Token{Text: stringText, Kind: TokenString})
					remaining = remaining[endQuote+2:]
					matched = true
				}
			}
		}

		if !matched {
			// Check for numbers
			numMatch := jsonNumberRegex.FindString(remaining)
			if numMatch != "" && strings.HasPrefix(remaining, numMatch) {
				tokens = append(tokens, Token{Text: numMatch, Kind: TokenNumber})
				remaining = remaining[len(numMatch):]
				matched = true
			}
		}

		if !matched {
			// Check for boolean and null
			for _, keyword := range []string{"true", "false", "null"} {
				if strings.HasPrefix(remaining, keyword) {
					// Make sure it's a whole word
					if len(remaining) == len(keyword) ||
						!IsAlphaNum(rune(remaining[len(keyword)])) {
						tokens = append(tokens, Token{Text: keyword, Kind: TokenConstant})
						remaining = remaining[len(keyword):]
						matched = true
						break
					}
				}
			}
		}

		if !matched {
			// Check for punctuation
			if strings.ContainsRune("{}[],:\"", rune(remaining[0])) {
				tokens = append(tokens, Token{Text: string(remaining[0]), Kind: TokenPunctuation})
				remaining = remaining[1:]
				matched = true
			}
		}

		if !matched {
			// Default - just add as plain
			tokens = append(tokens, Token{Text: string(remaining[0]), Kind: TokenPlain})
			remaining = remaining[1:]
		}
	}

	return tokens, state
}
