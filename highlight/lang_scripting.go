package highlight

import (
	"strings"
	"unicode"
)

// LuaLanguage provides syntax highlighting for Lua
type LuaLanguage struct{}

func (l *LuaLanguage) Name() string {
	return "Lua"
}

func (l *LuaLanguage) Extensions() []string {
	return []string{".lua"}
}

func (l *LuaLanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	tokens := []Token{}
	i := 0
	runes := []rune(line)

	keywords := []string{
		"and", "break", "do", "else", "elseif", "end", "false", "for", "function",
		"goto", "if", "in", "local", "nil", "not", "or", "repeat", "return",
		"then", "true", "until", "while",
	}

	builtins := []string{
		"assert", "collectgarbage", "dofile", "error", "getmetatable", "ipairs",
		"load", "loadfile", "next", "pairs", "pcall", "print", "rawequal",
		"rawget", "rawlen", "rawset", "require", "select", "setmetatable",
		"tonumber", "tostring", "type", "xpcall", "_G", "_VERSION",
	}

	// Handle multi-line comments
	if state.InMultilineComment {
		endIdx := strings.Index(line, "]]")
		if endIdx >= 0 {
			tokens = append(tokens, Token{
				Text: line[:endIdx+2],
				Kind: TokenComment,
			})
			state.InMultilineComment = false
			restTokens, _ := l.Highlight(line[endIdx+2:], state)
			tokens = append(tokens, restTokens...)
			return tokens, state
		} else {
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

		// Comments
		if i < len(runes)-1 && ch == '-' && runes[i+1] == '-' {
			// Check for multi-line comment --[[...]]
			if i+3 < len(runes) && runes[i+2] == '[' && runes[i+3] == '[' {
				j := i + 4
				endIdx := strings.Index(string(runes[j:]), "]]")
				if endIdx >= 0 {
					commentText := string(runes[i : j+endIdx+2])
					tokens = append(tokens, Token{Text: commentText, Kind: TokenComment})
					i = j + endIdx + 2
				} else {
					tokens = append(tokens, Token{Text: string(runes[i:]), Kind: TokenComment})
					state.InMultilineComment = true
					break
				}
				continue
			} else {
				// Single-line comment
				tokens = append(tokens, Token{
					Text: string(runes[i:]),
					Kind: TokenComment,
				})
				break
			}
		}

		// Regular strings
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

		// Numbers (including hex)
		if unicode.IsDigit(ch) || (ch == '0' && i+1 < len(runes) && (runes[i+1] == 'x' || runes[i+1] == 'X')) {
			j := i

			// Hexadecimal
			if ch == '0' && i+1 < len(runes) && (runes[i+1] == 'x' || runes[i+1] == 'X') {
				j += 2
				for j < len(runes) && IsHexDigit(runes[j]) {
					j++
				}
			} else {
				// Decimal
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

			if Contains(keywords, word) {
				tokenType = TokenKeyword
			} else if Contains(builtins, word) {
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
		if ch == '+' || ch == '-' || ch == '*' || ch == '/' || ch == '%' || ch == '^' || ch == '#' {
			tokens = append(tokens, Token{Text: string(ch), Kind: TokenOperator})
			i++
			continue
		}

		// Multi-character operators
		if ch == '=' || ch == '~' || ch == '<' || ch == '>' {
			j := i + 1
			if j < len(runes) {
				if (ch == '=' && runes[j] == '=') ||
					(ch == '~' && runes[j] == '=') ||
					(ch == '<' && runes[j] == '=') ||
					(ch == '>' && runes[j] == '=') {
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

		// String concatenation
		if ch == '.' && i+1 < len(runes) && runes[i+1] == '.' {
			j := i + 2
			if j < len(runes) && runes[j] == '.' {
				j++ // Vararg ...
			}
			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenOperator,
			})
			i = j
			continue
		}

		// Punctuation
		if ch == '(' || ch == ')' || ch == '[' || ch == ']' || ch == '{' || ch == '}' || ch == ',' || ch == ';' || ch == ':' {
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

// PerlLanguage provides syntax highlighting for Perl
type PerlLanguage struct{}

func (l *PerlLanguage) Name() string {
	return "Perl"
}

func (l *PerlLanguage) Extensions() []string {
	return []string{".pl", ".pm", ".perl"}
}

func (l *PerlLanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	tokens := []Token{}
	i := 0
	runes := []rune(line)

	keywords := []string{
		"if", "else", "elsif", "unless", "while", "until", "for", "foreach",
		"do", "sub", "package", "use", "require", "my", "our", "local",
		"return", "last", "next", "redo", "goto", "eval", "die", "warn",
		"print", "printf", "say", "open", "close", "read", "write",
		"chomp", "chop", "split", "join", "push", "pop", "shift", "unshift",
		"sort", "reverse", "grep", "map", "length", "substr", "index", "rindex",
		"tr", "s", "m", "qr", "q", "qq", "qw", "qx",
	}

	builtinVars := []string{
		"$_", "$@", "$!", "$?", "$$", "$0", "$1", "$2", "$3", "$4", "$5",
		"$6", "$7", "$8", "$9", "@_", "@ARGV", "%ENV", "$^O", "$]",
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

		// Variables $var, @array, %hash
		if ch == '$' || ch == '@' || ch == '%' {
			j := i + 1
			if j < len(runes) && runes[j] == '{' {
				// ${var} format
				j++
				for j < len(runes) && runes[j] != '}' {
					j++
				}
				if j < len(runes) {
					j++ // Include closing brace
				}
			} else {
				// Regular variable name
				for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_') {
					j++
				}
			}

			if j > i+1 {
				varName := string(runes[i:j])
				tokenType := TokenVariable

				// Check if it's a built-in variable
				if Contains(builtinVars, varName) {
					tokenType = TokenConstant
				}

				tokens = append(tokens, Token{
					Text: varName,
					Kind: tokenType,
				})
				i = j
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

		// Numbers
		if unicode.IsDigit(ch) {
			j := i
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

		// Identifiers and keywords
		if unicode.IsLetter(ch) || ch == '_' {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_') {
				j++
			}

			word := string(runes[i:j])
			var tokenType TokenType

			if Contains(keywords, word) {
				tokenType = TokenKeyword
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
		if ch == '=' || ch == '!' || ch == '<' || ch == '>' || ch == '+' || ch == '-' || ch == '*' || ch == '/' || ch == '%' || ch == '&' || ch == '|' || ch == '^' || ch == '~' {
			j := i + 1
			// Check for compound operators
			if j < len(runes) {
				if (ch == '=' && (runes[j] == '=' || runes[j] == '~')) ||
					(ch == '!' && (runes[j] == '=' || runes[j] == '~')) ||
					(ch == '<' && (runes[j] == '=' || runes[j] == '<')) ||
					(ch == '>' && (runes[j] == '=' || runes[j] == '>')) ||
					(ch == '+' && (runes[j] == '+' || runes[j] == '=')) ||
					(ch == '-' && (runes[j] == '-' || runes[j] == '=')) ||
					(ch == '*' && runes[j] == '=') ||
					(ch == '/' && runes[j] == '=') ||
					(ch == '%' && runes[j] == '=') ||
					(ch == '&' && runes[j] == '&') ||
					(ch == '|' && runes[j] == '|') {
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

		// Punctuation
		if ch == '(' || ch == ')' || ch == '[' || ch == ']' || ch == '{' || ch == '}' || ch == ',' || ch == ';' || ch == ':' {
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

// RubyLanguage provides syntax highlighting for Ruby
type RubyLanguage struct{}

func (l *RubyLanguage) Name() string {
	return "Ruby"
}

func (l *RubyLanguage) Extensions() []string {
	return []string{".rb", ".ruby"}
}

func (l *RubyLanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	tokens := []Token{}
	i := 0
	runes := []rune(line)

	keywords := []string{
		"alias", "and", "begin", "break", "case", "class", "def", "do", "else",
		"elsif", "end", "ensure", "false", "for", "if", "in", "module", "next",
		"nil", "not", "or", "redo", "rescue", "retry", "return", "self", "super",
		"then", "true", "undef", "unless", "until", "when", "while", "yield",
		"__FILE__", "__LINE__", "__ENCODING__",
	}

	builtins := []string{
		"puts", "print", "p", "gets", "chomp", "strip", "length", "size", "empty?",
		"include?", "start_with?", "end_with?", "split", "join", "gsub", "sub",
		"upcase", "downcase", "capitalize", "reverse", "sort", "uniq", "first",
		"last", "push", "pop", "shift", "unshift", "delete", "select", "reject",
		"map", "each", "times", "loop", "block_given?", "require", "load",
		"raise", "catch", "throw", "attr_reader", "attr_writer", "attr_accessor",
	}

	// Handle multi-line comments (=begin...=end)
	if state.InMultilineComment {
		if strings.HasPrefix(strings.TrimSpace(line), "=end") {
			tokens = append(tokens, Token{Text: line, Kind: TokenComment})
			state.InMultilineComment = false
			return tokens, state
		} else {
			return []Token{{Text: line, Kind: TokenComment}}, state
		}
	}

	// Check for multi-line comment start
	if strings.HasPrefix(strings.TrimSpace(line), "=begin") {
		tokens = append(tokens, Token{Text: line, Kind: TokenComment})
		state.InMultilineComment = true
		return tokens, state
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

		// Instance variables @var, class variables @@var
		if ch == '@' {
			j := i + 1
			if j < len(runes) && runes[j] == '@' {
				j++ // Class variable @@var
			}

			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_') {
				j++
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

		// Global variables $var
		if ch == '$' {
			j := i + 1
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_') {
				j++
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

		// Symbols :symbol
		if ch == ':' && i+1 < len(runes) && (unicode.IsLetter(runes[i+1]) || runes[i+1] == '_') {
			j := i + 1
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_' || runes[j] == '?' || runes[j] == '!') {
				j++
			}

			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenConstant,
			})
			i = j
			continue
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

		// Numbers
		if unicode.IsDigit(ch) {
			j := i

			// Handle different number formats
			if ch == '0' && i+1 < len(runes) {
				nextCh := runes[i+1]
				if nextCh == 'x' || nextCh == 'X' {
					// Hexadecimal
					j += 2
					for j < len(runes) && IsHexDigit(runes[j]) {
						j++
					}
				} else if nextCh == 'b' || nextCh == 'B' {
					// Binary
					j += 2
					for j < len(runes) && (runes[j] == '0' || runes[j] == '1') {
						j++
					}
				}
			}

			if j == i {
				// Regular decimal number
				for j < len(runes) && unicode.IsDigit(runes[j]) {
					j++
				}

				// Decimal part
				if j < len(runes) && runes[j] == '.' && j+1 < len(runes) && unicode.IsDigit(runes[j+1]) {
					j++
					for j < len(runes) && unicode.IsDigit(runes[j]) {
						j++
					}
				}
			}

			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenNumber,
			})
			i = j
			continue
		}

		// Constants (starting with uppercase)
		if unicode.IsUpper(ch) {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_') {
				j++
			}

			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenConstant,
			})
			i = j
			continue
		}

		// Identifiers and keywords
		if unicode.IsLetter(ch) || ch == '_' {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_' || runes[j] == '?' || runes[j] == '!') {
				j++
			}

			word := string(runes[i:j])
			var tokenType TokenType

			if Contains(keywords, word) {
				tokenType = TokenKeyword
			} else if Contains(builtins, word) {
				tokenType = TokenFunction
			} else {
				// Check if followed by '(' - likely a method call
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
		if ch == '=' || ch == '!' || ch == '<' || ch == '>' || ch == '+' || ch == '-' || ch == '*' || ch == '/' || ch == '%' || ch == '&' || ch == '|' || ch == '^' || ch == '~' {
			j := i + 1
			// Check for compound operators
			if j < len(runes) {
				if (ch == '=' && (runes[j] == '=' || runes[j] == '~')) ||
					(ch == '!' && (runes[j] == '=' || runes[j] == '~')) ||
					(ch == '<' && (runes[j] == '=' || runes[j] == '<')) ||
					(ch == '>' && (runes[j] == '=' || runes[j] == '>')) ||
					(ch == '+' && runes[j] == '=') ||
					(ch == '-' && runes[j] == '=') ||
					(ch == '*' && (runes[j] == '=' || runes[j] == '*')) ||
					(ch == '/' && runes[j] == '=') ||
					(ch == '%' && runes[j] == '=') ||
					(ch == '&' && runes[j] == '&') ||
					(ch == '|' && runes[j] == '|') {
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

		// Range operator
		if ch == '.' && i+1 < len(runes) && runes[i+1] == '.' {
			j := i + 2
			if j < len(runes) && runes[j] == '.' {
				j++ // ... (exclusive range)
			}
			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenOperator,
			})
			i = j
			continue
		}

		// Punctuation
		if ch == '(' || ch == ')' || ch == '[' || ch == ']' || ch == '{' || ch == '}' || ch == ',' || ch == ';' || ch == '.' {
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

// PowerShellLanguage provides syntax highlighting for PowerShell
type PowerShellLanguage struct{}

func (l *PowerShellLanguage) Name() string {
	return "PowerShell"
}

func (l *PowerShellLanguage) Extensions() []string {
	return []string{".ps1", ".psm1", ".psd1"}
}

func (l *PowerShellLanguage) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	tokens := []Token{}
	i := 0
	runes := []rune(line)

	keywords := []string{
		"begin", "break", "catch", "class", "continue", "data", "define", "do", "dynamicparam",
		"else", "elseif", "end", "exit", "filter", "finally", "for", "foreach", "from",
		"function", "if", "in", "param", "process", "return", "switch", "throw", "trap",
		"try", "until", "using", "var", "while", "workflow", "parallel", "sequence",
		"inlinescript", "configuration", "enum", "hidden", "static", "interface",
	}

	cmdlets := []string{
		"Get-ChildItem", "Get-Content", "Set-Content", "Get-Location", "Set-Location",
		"Copy-Item", "Move-Item", "Remove-Item", "New-Item", "Test-Path", "Write-Host",
		"Write-Output", "Read-Host", "Clear-Host", "Get-Process", "Stop-Process",
		"Start-Process", "Get-Service", "Start-Service", "Stop-Service", "Restart-Service",
		"Get-Help", "Get-Command", "Get-Member", "Where-Object", "ForEach-Object",
		"Select-Object", "Sort-Object", "Group-Object", "Measure-Object", "Tee-Object",
		"Out-File", "Out-String", "Export-Csv", "Import-Csv",
		"ConvertTo-Json", "ConvertFrom-Json", "Invoke-RestMethod", "Invoke-WebRequest",
	}

	// Handle multi-line comments
	if state.InMultilineComment {
		endIdx := strings.Index(line, "#>")
		if endIdx >= 0 {
			tokens = append(tokens, Token{
				Text: line[:endIdx+2],
				Kind: TokenComment,
			})
			state.InMultilineComment = false
			restTokens, _ := l.Highlight(line[endIdx+2:], state)
			tokens = append(tokens, restTokens...)
			return tokens, state
		} else {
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

		// Single-line comments
		if ch == '#' {
			// Check for multi-line comment start
			if i < len(runes)-1 && runes[i+1] == '<' {
				endIdx := strings.Index(string(runes[i+2:]), "#>")
				if endIdx >= 0 {
					commentText := string(runes[i : i+2+endIdx+2])
					tokens = append(tokens, Token{Text: commentText, Kind: TokenComment})
					i += 2 + endIdx + 2
				} else {
					tokens = append(tokens, Token{Text: string(runes[i:]), Kind: TokenComment})
					state.InMultilineComment = true
					break
				}
				continue
			} else {
				tokens = append(tokens, Token{
					Text: string(runes[i:]),
					Kind: TokenComment,
				})
				break
			}
		}

		// Variables $variable
		if ch == '$' {
			j := i + 1
			if j < len(runes) && runes[j] == '{' {
				// ${variable} format
				j++
				for j < len(runes) && runes[j] != '}' {
					j++
				}
				if j < len(runes) {
					j++ // Include closing brace
				}
			} else {
				// $variable format
				for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_' || runes[j] == ':') {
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

		// Quoted strings
		if ch == '"' || ch == '\'' {
			delimiter := ch
			j := i + 1
			escaped := false

			for j < len(runes) {
				if runes[j] == '`' && !escaped && delimiter == '"' {
					// PowerShell escape character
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

		// Parameters -Parameter
		if ch == '-' && i+1 < len(runes) && unicode.IsLetter(runes[i+1]) {
			j := i + 1
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_') {
				j++
			}

			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenOperator,
			})
			i = j
			continue
		}

		// Cmdlets and identifiers
		if unicode.IsLetter(ch) || ch == '_' {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_' || runes[j] == '-') {
				j++
			}

			word := string(runes[i:j])
			var tokenType TokenType

			if Contains(keywords, strings.ToLower(word)) {
				tokenType = TokenKeyword
			} else if Contains(cmdlets, word) || strings.Contains(word, "-") {
				// Cmdlets typically have a Verb-Noun format
				tokenType = TokenFunction
			} else {
				tokenType = TokenPlain
			}

			tokens = append(tokens, Token{Text: word, Kind: tokenType})
			i = j
			continue
		}

		// Punctuation
		if ch == '(' || ch == ')' || ch == '[' || ch == ']' || ch == '{' || ch == '}' || ch == ',' || ch == ';' || ch == '|' {
			tokens = append(tokens, Token{Text: string(ch), Kind: TokenPunctuation})
			i++
			continue
		}

		// Operators
		if ch == '=' || ch == '+' || ch == '*' || ch == '/' || ch == '%' || ch == '!' {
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
