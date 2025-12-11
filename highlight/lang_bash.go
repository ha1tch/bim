package highlight

import (
	"unicode"
)

// BashLanguage provides syntax highlighting for Bash/Shell scripts
type BashLanguage struct{}

func (l *BashLanguage) Name() string {
	return "Bash/Shell"
}

func (l *BashLanguage) Extensions() []string {
	return []string{".sh", ".bash", ".zsh"}
}

func (l *BashLanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	tokens := []Token{}
	i := 0
	runes := []rune(line)

	// Shell keywords and built-ins
	keywords := []string{
		"if", "then", "else", "elif", "fi", "case", "esac", "for", "while",
		"until", "do", "done", "function", "select", "time", "in",
	}

	builtins := []string{
		"echo", "printf", "read", "cd", "pwd", "ls", "cp", "mv", "rm", "mkdir",
		"chmod", "chown", "grep", "sed", "awk", "sort", "uniq", "head", "tail",
		"cat", "less", "more", "find", "which", "whereis", "alias", "unalias",
		"export", "set", "unset", "source", "exit", "return", "break", "continue",
		"test", "true", "false", "shift", "eval", "exec", "trap", "wait",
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

		// Variables $VAR, ${VAR}, $1, $@, etc.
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
			} else if j < len(runes) && (runes[j] == '@' || runes[j] == '*' || runes[j] == '#' || runes[j] == '?' || runes[j] == '$' || runes[j] == '!' || runes[j] == '-') {
				// Special variables $@, $*, $#, $?, $$, $!, $-
				j++
			} else if j < len(runes) && unicode.IsDigit(runes[j]) {
				// Positional parameters $1, $2, etc.
				for j < len(runes) && unicode.IsDigit(runes[j]) {
					j++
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

		// Command substitution $(command) or `command`
		if ch == '$' && i+1 < len(runes) && runes[i+1] == '(' {
			j := i + 2
			depth := 1
			for j < len(runes) && depth > 0 {
				if runes[j] == '(' {
					depth++
				} else if runes[j] == ')' {
					depth--
				}
				j++
			}
			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenFunction,
			})
			i = j
			continue
		}

		if ch == '`' {
			j := i + 1
			for j < len(runes) && runes[j] != '`' {
				j++
			}
			if j < len(runes) {
				j++ // Include closing backtick
			}
			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenFunction,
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
				if runes[j] == '\\' && !escaped && delimiter == '"' {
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

		// File redirections and operators
		if ch == '>' || ch == '<' || ch == '|' || ch == '&' {
			j := i + 1
			if j < len(runes) {
				// Check for compound operators
				if (ch == '>' && runes[j] == '>') ||
					(ch == '<' && runes[j] == '<') ||
					(ch == '|' && runes[j] == '|') ||
					(ch == '&' && runes[j] == '&') ||
					(ch == '>' && runes[j] == '&') ||
					(ch == '<' && runes[j] == '&') {
					j++
				}
			}
			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenOperator,
			})
			i = j
			continue
		}

		// Commands, keywords, and identifiers
		if unicode.IsLetter(ch) || ch == '_' {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_' || runes[j] == '-') {
				j++
			}

			word := string(runes[i:j])
			var tokenType TokenType

			if Contains(keywords, word) {
				tokenType = TokenKeyword
			} else if Contains(builtins, word) {
				tokenType = TokenFunction
			} else {
				tokenType = TokenPlain
			}

			tokens = append(tokens, Token{Text: word, Kind: tokenType})
			i = j
			continue
		}

		// Punctuation and special characters
		if ch == ';' || ch == '(' || ch == ')' || ch == '[' || ch == ']' || ch == '{' || ch == '}' {
			tokens = append(tokens, Token{Text: string(ch), Kind: TokenPunctuation})
			i++
			continue
		}

		// Other operators
		if ch == '=' || ch == '!' || ch == '+' || ch == '-' {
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
