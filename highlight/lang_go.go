package highlight

import (
	"strings"
	"unicode"
)

// GoLanguage provides syntax highlighting for Go
type GoLanguage struct {
	keywords  []string
	types     []string
	builtins  []string
}

func (l *GoLanguage) Name() string {
	return "Go"
}

func (l *GoLanguage) Extensions() []string {
	return []string{".go"}
}

func (l *GoLanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	// Initialize keyword lists if not already done
	if l.keywords == nil {
		l.keywords = []string{
			"break", "case", "chan", "const", "continue",
			"default", "defer", "else", "fallthrough", "for",
			"func", "go", "goto", "if", "import",
			"interface", "map", "package", "range", "return",
			"select", "struct", "switch", "type", "var",
		}
		l.types = []string{
			"bool", "byte", "complex64", "complex128", "error",
			"float32", "float64", "int", "int8", "int16",
			"int32", "int64", "rune", "string", "uint",
			"uint8", "uint16", "uint32", "uint64", "uintptr",
		}
		l.builtins = []string{
			"append", "cap", "close", "complex", "copy",
			"delete", "imag", "len", "make", "new",
			"panic", "print", "println", "real", "recover",
		}
	}

	tokens := []Token{}
	i := 0
	runes := []rune(line)

	// Handle multi-line raw strings (backticks)
	if state.InMultilineString && state.StringDelimiter == '`' {
		endIdx := strings.Index(line, "`")
		if endIdx >= 0 {
			tokens = append(tokens, Token{
				Text: line[:endIdx+1],
				Kind: TokenString,
			})
			state.InMultilineString = false
			// Continue processing rest of line
			if endIdx+1 < len(line) {
				restTokens, _ := l.Highlight(line[endIdx+1:], state)
				tokens = append(tokens, restTokens...)
			}
			return tokens, state
		} else {
			// Entire line is part of string
			return []Token{{Text: line, Kind: TokenString}}, state
		}
	}

	// Handle multi-line comments
	if state.InMultilineComment {
		// Look for end of comment
		endIdx := strings.Index(line, "*/")
		if endIdx >= 0 {
			tokens = append(tokens, Token{
				Text: line[:endIdx+2],
				Kind: TokenComment,
			})
			state.InMultilineComment = false
			// Continue processing rest of line
			restTokens, _ := l.Highlight(line[endIdx+2:], state)
			tokens = append(tokens, restTokens...)
			return tokens, state
		} else {
			// Entire line is comment
			return []Token{{Text: line, Kind: TokenComment}}, state
		}
	}

	for i < len(runes) {
		ch := runes[i]

		// Skip whitespace
		if unicode.IsSpace(ch) {
			tokens = append(tokens, Token{Text: string(ch), Kind: TokenPlain})
			i++
			continue
		}

		// Single-line comment
		if i < len(runes)-1 && ch == '/' && runes[i+1] == '/' {
			tokens = append(tokens, Token{
				Text: string(runes[i:]),
				Kind: TokenComment,
			})
			break
		}

		// Multi-line comment start
		if i < len(runes)-1 && ch == '/' && runes[i+1] == '*' {
			endIdx := strings.Index(string(runes[i+2:]), "*/")
			if endIdx >= 0 {
				commentText := string(runes[i : i+2+endIdx+2])
				tokens = append(tokens, Token{Text: commentText, Kind: TokenComment})
				i += 2 + endIdx + 2
			} else {
				// Comment continues to next line
				tokens = append(tokens, Token{Text: string(runes[i:]), Kind: TokenComment})
				state.InMultilineComment = true
				break
			}
			continue
		}

		// String literals
		if ch == '"' || ch == '`' {
			delimiter := ch
			j := i + 1
			escaped := false

			// For backtick strings (raw strings)
			if delimiter == '`' {
				// Check for multi-line backtick strings
				for j < len(runes) && runes[j] != '`' {
					j++
				}
				if j < len(runes) {
					// Found closing backtick
					j++
					tokens = append(tokens, Token{
						Text: string(runes[i:j]),
						Kind: TokenString,
					})
					i = j
				} else {
					// Multi-line raw string starts here
					tokens = append(tokens, Token{Text: string(runes[i:]), Kind: TokenString})
					state.InMultilineString = true
					state.StringDelimiter = '`'
					break
				}
			} else {
				// For quoted strings, handle escaping
				for j < len(runes) {
					if runes[j] == '\\' && !escaped {
						escaped = true
						j++
						if j >= len(runes) {
							break
						}
						continue
					}
					if runes[j] == '"' && !escaped {
						break
					}
					escaped = false
					j++
				}

				if j < len(runes) {
					j++ // Include closing delimiter
				}

				tokens = append(tokens, Token{
					Text: string(runes[i:j]),
					Kind: TokenString,
				})
				i = j
			}
			continue
		}

		// Character literals
		if ch == '\'' {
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
				if runes[j] == '\'' && !escaped {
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

		// Numbers
		if unicode.IsDigit(ch) {
			j := i
			hasDecimal := false
			hasExp := false

			for j < len(runes) {
				if unicode.IsDigit(runes[j]) || runes[j] == '_' {
					j++
				} else if runes[j] == '.' && !hasDecimal && !hasExp {
					hasDecimal = true
					j++
				} else if (runes[j] == 'e' || runes[j] == 'E') && !hasExp {
					hasExp = true
					j++
					if j < len(runes) && (runes[j] == '+' || runes[j] == '-') {
						j++
					}
				} else if runes[j] == 'x' && i == j-1 && runes[i] == '0' {
					// Hexadecimal
					j++
					for j < len(runes) && (IsHexDigit(runes[j]) || runes[j] == '_') {
						j++
					}
					break
				} else if runes[j] == 'b' && i == j-1 && runes[i] == '0' {
					// Binary
					j++
					for j < len(runes) && (runes[j] == '0' || runes[j] == '1' || runes[j] == '_') {
						j++
					}
					break
				} else {
					break
				}
			}

			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenNumber,
			})
			i = j
			continue
		}

		// Identifiers and keywords
		if unicode.IsLetter(ch) || ch == '_' {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_') {
				j++
			}

			word := string(runes[i:j])
			var tokenType TokenType

			if Contains(l.keywords, word) {
				tokenType = TokenKeyword
			} else if Contains(l.types, word) {
				tokenType = TokenKind
			} else if Contains(l.builtins, word) {
				tokenType = TokenFunction
			} else {
				// Check if followed by '(' - likely a function call
				k := j
				for k < len(runes) && unicode.IsSpace(runes[k]) {
					k++
				}
				if k < len(runes) && runes[k] == '(' {
					tokenType = TokenFunction
				} else {
					tokenType = TokenPlain
				}
			}

			tokens = append(tokens, Token{Text: word, Kind: tokenType})
			i = j
			continue
		}

		// Operators and punctuation
		if IsOperator(ch) {
			// Check for multi-character operators
			if i < len(runes)-1 {
				twoChar := string(runes[i : i+2])
				multiCharOps := []string{"==", "!=", "<=", ">=", "&&", "||", "++", "--", "<<", ">>", ":=", "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<=", ">>="}
				if Contains(multiCharOps, twoChar) {
					tokens = append(tokens, Token{Text: twoChar, Kind: TokenOperator})
					i += 2
					continue
				}
			}
			tokens = append(tokens, Token{Text: string(ch), Kind: TokenOperator})
			i++
			continue
		}

		if IsPunctuation(ch) {
			tokens = append(tokens, Token{Text: string(ch), Kind: TokenPunctuation})
			i++
			continue
		}

		// Default
		tokens = append(tokens, Token{Text: string(ch), Kind: TokenPlain})
		i++
	}

	return tokens, state
}
