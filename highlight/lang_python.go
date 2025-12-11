package highlight

import (
	"strings"
	"unicode"
)

// PythonLanguage provides syntax highlighting for Python
type PythonLanguage struct {
	keywords []string
	builtins []string
}

func (l *PythonLanguage) Name() string {
	return "Python"
}

func (l *PythonLanguage) Extensions() []string {
	return []string{".py", ".pyw"}
}

func (l *PythonLanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	// Initialize keyword lists
	if l.keywords == nil {
		l.keywords = []string{
			"False", "None", "True", "and", "as", "assert", "async", "await",
			"break", "class", "continue", "def", "del", "elif", "else", "except",
			"finally", "for", "from", "global", "if", "import", "in", "is",
			"lambda", "nonlocal", "not", "or", "pass", "raise", "return",
			"try", "while", "with", "yield",
		}
		l.builtins = []string{
			"abs", "all", "any", "ascii", "bin", "bool", "bytearray", "bytes",
			"callable", "chr", "classmethod", "compile", "complex", "delattr",
			"dict", "dir", "divmod", "enumerate", "eval", "exec", "filter",
			"float", "format", "frozenset", "getattr", "globals", "hasattr",
			"hash", "help", "hex", "id", "input", "int", "isinstance",
			"issubclass", "iter", "len", "list", "locals", "map", "max",
			"memoryview", "min", "next", "object", "oct", "open", "ord",
			"pow", "print", "property", "range", "repr", "reversed", "round",
			"set", "setattr", "slice", "sorted", "staticmethod", "str", "sum",
			"super", "tuple", "type", "vars", "zip",
		}
	}

	tokens := []Token{}
	i := 0
	runes := []rune(line)

	// Handle multi-line strings (triple quotes)
	if state.InMultilineString {
		delimiter := string(state.StringDelimiter) + string(state.StringDelimiter) + string(state.StringDelimiter)
		endIdx := strings.Index(line, delimiter)
		if endIdx >= 0 {
			tokens = append(tokens, Token{
				Text: line[:endIdx+3],
				Kind: TokenString,
			})
			state.InMultilineString = false
			// Continue processing rest of line
			restTokens, _ := l.Highlight(line[endIdx+3:], state)
			tokens = append(tokens, restTokens...)
			return tokens, state
		} else {
			// Entire line is string
			return []Token{{Text: line, Kind: TokenString}}, state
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

		// Comments
		if ch == '#' {
			tokens = append(tokens, Token{
				Text: string(runes[i:]),
				Kind: TokenComment,
			})
			break
		}

		// Triple-quoted strings
		if i < len(runes)-2 {
			threeChars := string(runes[i : i+3])
			if threeChars == "\"\"\"" || threeChars == "'''" {
				delimiter := runes[i]
				// Look for closing triple quote
				endIdx := strings.Index(string(runes[i+3:]), threeChars)
				if endIdx >= 0 {
					stringText := string(runes[i : i+3+endIdx+3])
					tokens = append(tokens, Token{Text: stringText, Kind: TokenString})
					i += 3 + endIdx + 3
				} else {
					// Multi-line string starts here
					tokens = append(tokens, Token{Text: string(runes[i:]), Kind: TokenString})
					state.InMultilineString = true
					state.StringDelimiter = delimiter
					break
				}
				continue
			}
		}

		// String literals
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

		// Decorators
		if ch == '@' {
			j := i + 1
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_' || runes[j] == '.') {
				j++
			}
			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenDirective,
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
				} else if runes[j] == 'j' || runes[j] == 'J' {
					// Complex number
					j++
					break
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
				} else if runes[j] == 'o' && i == j-1 && runes[i] == '0' {
					// Octal
					j++
					for j < len(runes) && ((runes[j] >= '0' && runes[j] <= '7') || runes[j] == '_') {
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

		// Operators
		if IsOperator(ch) {
			// Check for multi-character operators
			if i < len(runes)-1 {
				twoChar := string(runes[i : i+2])
				multiCharOps := []string{"==", "!=", "<=", ">=", "//", "**", "+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "<<", ">>", "->"}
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

		// Punctuation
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
