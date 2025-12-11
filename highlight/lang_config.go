package highlight

import (
	"strings"
	"unicode"
)

// TOMLLanguage provides syntax highlighting for TOML
type TOMLLanguage struct{}

func (l *TOMLLanguage) Name() string {
	return "TOML"
}

func (l *TOMLLanguage) Extensions() []string {
	return []string{".toml"}
}

func (l *TOMLLanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	tokens := []Token{}
	i := 0
	runes := []rune(line)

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

		// Section headers [section] or [[array.of.tables]]
		if ch == '[' {
			j := i + 1
			isArrayOfTables := false

			// Check for array of tables [[...]]
			if j < len(runes) && runes[j] == '[' {
				isArrayOfTables = true
				j++
			}

			// Find closing bracket(s)
			for j < len(runes) && runes[j] != ']' {
				j++
			}

			if j < len(runes) {
				j++ // Include first closing bracket
				if isArrayOfTables && j < len(runes) && runes[j] == ']' {
					j++ // Include second closing bracket
				}
			}

			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenDirective,
			})
			i = j
			continue
		}

		// Strings
		if ch == '"' || ch == '\'' {
			delimiter := ch
			j := i + 1
			escaped := false

			// Check for multiline strings (triple quotes)
			if i+2 < len(runes) && runes[i+1] == delimiter && runes[i+2] == delimiter {
				// Multiline string
				j = i + 3
				for j < len(runes)-2 {
					if runes[j] == delimiter && runes[j+1] == delimiter && runes[j+2] == delimiter {
						j += 3
						break
					}
					j++
				}
			} else {
				// Regular string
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
			}

			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenString,
			})
			i = j
			continue
		}

		// Numbers (integers, floats, hex, octal, binary)
		if unicode.IsDigit(ch) || (ch == '-' || ch == '+') {
			j := i
			if ch == '-' || ch == '+' {
				j++
			}

			// Check for special number formats
			if j < len(runes) && runes[j] == '0' && j+1 < len(runes) {
				nextCh := runes[j+1]
				if nextCh == 'x' || nextCh == 'X' {
					// Hexadecimal
					j += 2
					for j < len(runes) && (IsHexDigit(runes[j]) || runes[j] == '_') {
						j++
					}
				} else if nextCh == 'o' || nextCh == 'O' {
					// Octal
					j += 2
					for j < len(runes) && ((runes[j] >= '0' && runes[j] <= '7') || runes[j] == '_') {
						j++
					}
				} else if nextCh == 'b' || nextCh == 'B' {
					// Binary
					j += 2
					for j < len(runes) && (runes[j] == '0' || runes[j] == '1' || runes[j] == '_') {
						j++
					}
				}
			}

			if j == i || (j == i+1 && (runes[i] == '-' || runes[i] == '+')) {
				// Regular decimal number
				for j < len(runes) && (unicode.IsDigit(runes[j]) || runes[j] == '_') {
					j++
				}

				// Decimal part
				if j < len(runes) && runes[j] == '.' {
					j++
					for j < len(runes) && (unicode.IsDigit(runes[j]) || runes[j] == '_') {
						j++
					}
				}

				// Exponential part
				if j < len(runes) && (runes[j] == 'e' || runes[j] == 'E') {
					j++
					if j < len(runes) && (runes[j] == '+' || runes[j] == '-') {
						j++
					}
					for j < len(runes) && (unicode.IsDigit(runes[j]) || runes[j] == '_') {
						j++
					}
				}
			}

			if j > i {
				tokens = append(tokens, Token{
					Text: string(runes[i:j]),
					Kind: TokenNumber,
				})
				i = j
				continue
			}
		}

		// Keys and identifiers
		if unicode.IsLetter(ch) || ch == '_' {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_' || runes[j] == '-') {
				j++
			}

			word := string(runes[i:j])
			var tokenType TokenType

			// Check for boolean values
			if word == "true" || word == "false" {
				tokenType = TokenConstant
			} else {
				// Check if it's a key (followed by =)
				k := j
				for k < len(runes) && unicode.IsSpace(runes[k]) {
					k++
				}
				if k < len(runes) && runes[k] == '=' {
					tokenType = TokenFunction // Use function color for keys
				} else {
					tokenType = TokenPlain
				}
			}

			tokens = append(tokens, Token{Text: word, Kind: tokenType})
			i = j
			continue
		}

		// Punctuation
		if ch == '=' || ch == '[' || ch == ']' || ch == '{' || ch == '}' || ch == ',' || ch == '.' {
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

// INILanguage provides syntax highlighting for INI/config files
type INILanguage struct{}

func (l *INILanguage) Name() string {
	return "INI"
}

func (l *INILanguage) Extensions() []string {
	return []string{".ini", ".conf", ".cfg", ".config"}
}

func (l *INILanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	tokens := []Token{}
	i := 0
	runes := []rune(line)
	trimmed := strings.TrimSpace(line)

	// Empty line
	if len(trimmed) == 0 {
		return []Token{{Text: line, Kind: TokenPlain}}, state
	}

	for i < len(runes) {
		ch := runes[i]

		// Skip leading whitespace
		if unicode.IsSpace(ch) {
			tokens = append(tokens, Token{Text: string(ch), Kind: TokenPlain})
			i++
			continue
		}

		// Comments (# or ;)
		if ch == '#' || ch == ';' {
			tokens = append(tokens, Token{
				Text: string(runes[i:]),
				Kind: TokenComment,
			})
			break
		}

		// Section headers [section]
		if ch == '[' {
			j := i + 1
			for j < len(runes) && runes[j] != ']' {
				j++
			}
			if j < len(runes) {
				j++ // Include closing bracket
			}

			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenDirective,
			})
			i = j
			continue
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

		// Numbers
		if unicode.IsDigit(ch) || (ch == '-' && i+1 < len(runes) && unicode.IsDigit(runes[i+1])) {
			j := i
			if ch == '-' {
				j++
			}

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

			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenNumber,
			})
			i = j
			continue
		}

		// Keys and values
		if unicode.IsLetter(ch) || ch == '_' {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_' || runes[j] == '-' || runes[j] == '.') {
				j++
			}

			word := string(runes[i:j])
			var tokenType TokenType

			// Check for boolean values
			lowerWord := strings.ToLower(word)
			boolValues := []string{"true", "false", "yes", "no", "on", "off", "enabled", "disabled"}
			if Contains(boolValues, lowerWord) {
				tokenType = TokenConstant
			} else {
				// Check if it's a key (followed by = or :)
				k := j
				for k < len(runes) && unicode.IsSpace(runes[k]) {
					k++
				}
				if k < len(runes) && (runes[k] == '=' || runes[k] == ':') {
					tokenType = TokenFunction // Use function color for keys
				} else {
					tokenType = TokenPlain
				}
			}

			tokens = append(tokens, Token{Text: word, Kind: tokenType})
			i = j
			continue
		}

		// Assignment operators
		if ch == '=' || ch == ':' {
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

// DockerfileLanguage provides syntax highlighting for Dockerfiles
type DockerfileLanguage struct{}

func (l *DockerfileLanguage) Name() string {
	return "Dockerfile"
}

func (l *DockerfileLanguage) Extensions() []string {
	return []string{".dockerfile"}
}

// MatchesFilename checks if a filename is a Dockerfile
func (l *DockerfileLanguage) MatchesFilename(filename string) bool {
	base := strings.ToLower(filename)
	return base == "dockerfile" || strings.HasSuffix(base, ".dockerfile")
}

func (l *DockerfileLanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	tokens := []Token{}
	i := 0
	runes := []rune(line)
	trimmed := strings.TrimSpace(line)

	// Empty line
	if len(trimmed) == 0 {
		return []Token{{Text: line, Kind: TokenPlain}}, state
	}

	// Initialize Dockerfile instructions
	instructions := []string{
		"FROM", "RUN", "CMD", "LABEL", "MAINTAINER", "EXPOSE", "ENV",
		"ADD", "COPY", "ENTRYPOINT", "VOLUME", "USER", "WORKDIR", "ARG",
		"ONBUILD", "STOPSIGNAL", "HEALTHCHECK", "SHELL",
	}

	for i < len(runes) {
		ch := runes[i]

		// Skip leading whitespace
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

		// Environment variables ${VAR} or $VAR
		if ch == '$' {
			j := i + 1
			if j < len(runes) && runes[j] == '{' {
				// ${VAR} format
				j++
				for j < len(runes) && runes[j] != '}' {
					j++
				}
				if j < len(runes) {
					j++ // Include closing brace
				}
			} else {
				// $VAR format
				for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_') {
					j++
				}
			}

			if j > i+1 {
				tokens = append(tokens, Token{
					Text: string(runes[i:j]),
					Kind: TokenVariable,
				})
				i = j
				continue
			}
		}

		// Numbers
		if unicode.IsDigit(ch) {
			j := i
			for j < len(runes) && unicode.IsDigit(runes[j]) {
				j++
			}

			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenNumber,
			})
			i = j
			continue
		}

		// Instructions and identifiers
		if unicode.IsLetter(ch) || ch == '_' {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_' || runes[j] == '-') {
				j++
			}

			word := strings.ToUpper(string(runes[i:j]))
			var tokenType TokenType

			// Check if it's a Dockerfile instruction
			if Contains(instructions, word) {
				tokenType = TokenKeyword
			} else {
				// Check for common flags
				originalWord := string(runes[i:j])
				if strings.HasPrefix(originalWord, "--") {
					tokenType = TokenOperator
				} else {
					tokenType = TokenPlain
				}
			}

			tokens = append(tokens, Token{Text: string(runes[i:j]), Kind: tokenType})
			i = j
			continue
		}

		// Special Dockerfile operators and punctuation
		if ch == '=' || ch == '[' || ch == ']' || ch == '{' || ch == '}' || ch == ',' || ch == ':' {
			tokens = append(tokens, Token{Text: string(ch), Kind: TokenPunctuation})
			i++
			continue
		}

		// Line continuation backslash
		if ch == '\\' && i == len(runes)-1 {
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
