package highlight

import (
	"unicode"
)

// UALLanguage provides syntax highlighting for UAL (Universal Assembly Language)
// UAL is a stack-based language that compiles to Go, designed for data pipelines,
// concurrent coordination, and embedded computation.
type UALLanguage struct{}

func (l *UALLanguage) Name() string {
	return "ual"
}

func (l *UALLanguage) Extensions() []string {
	return []string{".ual"}
}

// UAL keywords organized by category
var ualKeywords = map[string]bool{
	// Control flow
	"if": true, "elseif": true, "else": true,
	"while": true, "break": true, "continue": true,
	"return": true,

	// Declarations
	"func": true, "var": true, "let": true,

	// Stack creation and operations
	"stack": true, "new": true,
	"push": true, "pop": true, "peek": true,
	"set": true, "get": true,

	// Constructs (also matched with leading dot)
	"compute": true, "select": true, "consider": true,

	// Error handling
	"try": true, "catch": true, "finally": true,
	"panic": true, "recover": true,

	// Concurrency
	"timeout": true, "retry": true, "restart": true,

	// Walk operations
	"walk": true, "filter": true, "reduce": true, "map": true,
	"bring": true,

	// Status
	"status": true,

	// Self reference (for compute blocks)
	"self": true,

	// Entry point
	"main": true,
}

// UAL types
var ualTypes = map[string]bool{
	"i64":    true,
	"u64":    true,
	"f64":    true,
	"bool":   true,
	"string": true,
	"bytes":  true,
}

// UAL perspectives (stack access modes)
var ualPerspectives = map[string]bool{
	"LIFO":    true,
	"FIFO":    true,
	"Indexed": true,
	"Hash":    true,
}

// UAL built-in constants
var ualConstants = map[string]bool{
	"true":  true,
	"false": true,
	"ok":    true,
	"error": true,
	"cap":   true, // used in stack.new(type, cap: N)
}

// UAL Forth-style stack operators
var ualOperators = map[string]bool{
	// Arithmetic
	"add": true, "sub": true, "mul": true, "div": true, "mod": true,
	"neg": true, "abs": true, "inc": true, "dec": true,
	"min": true, "max": true,

	// Stack manipulation
	"dup": true, "drop": true, "swap": true, "over": true, "rot": true,
	"tor": true, "fromr": true,

	// Comparison (results go to @bool)
	"eq": true, "ne": true, "lt": true, "gt": true, "le": true, "ge": true,

	// Bitwise
	"band": true, "bor": true, "bxor": true, "bnot": true,
	"shl": true, "shr": true,

	// I/O
	"print": true, "dot": true,

	// Stack/view operations
	"len": true, "on": true, "take": true, "play": true,
	"perspective": true,

	// Stack methods
	"has": true, "clear": true,
}

// UAL math functions (available inside compute blocks)
var ualMathFuncs = map[string]bool{
	"sqrt":  true,
	"sin":   true,
	"cos":   true,
	"tan":   true,
	"asin":  true,
	"acos":  true,
	"atan":  true,
	"atan2": true,
	"log":   true,
	"log10": true,
	"exp":   true,
	"pow":   true,
	"floor": true,
	"ceil":  true,
	"round": true,
}

// UAL special stack names that act like keywords
var ualSpecialStacks = map[string]bool{
	"@dstack": true, // Default data stack
	"@rstack": true, // Return stack
	"@bool":   true, // Boolean results
	"@error":  true, // Error stack
	"@spawn":  true, // Spawn tasks
	"@defer":  true, // Deferred cleanup
}

func (l *UALLanguage) Highlight(line string, state *State) ([]Token, *State) {
	var tokens []Token
	runes := []rune(line)
	i := 0
	n := len(runes)

	newState := state.Clone()

	// Handle multiline comment continuation
	if state.InMultilineComment {
		start := i
		for i < n {
			if i+1 < n && runes[i] == '*' && runes[i+1] == '/' {
				i += 2
				newState.InMultilineComment = false
				break
			}
			i++
		}
		tokens = append(tokens, Token{
			Text: string(runes[start:i]),
			Kind: TokenComment,
		})
		if i >= n {
			return tokens, newState
		}
	}

	for i < n {
		// Skip whitespace
		if unicode.IsSpace(runes[i]) {
			start := i
			for i < n && unicode.IsSpace(runes[i]) {
				i++
			}
			tokens = append(tokens, Token{
				Text: string(runes[start:i]),
				Kind: TokenPlain,
			})
			continue
		}

		// Single-line comment: -- (UAL style)
		if i+1 < n && runes[i] == '-' && runes[i+1] == '-' {
			tokens = append(tokens, Token{
				Text: string(runes[i:]),
				Kind: TokenComment,
			})
			break
		}

		// Single-line comment: // (Go style)
		if i+1 < n && runes[i] == '/' && runes[i+1] == '/' {
			tokens = append(tokens, Token{
				Text: string(runes[i:]),
				Kind: TokenComment,
			})
			break
		}

		// Multi-line comment: /* ... */ (Go style)
		if i+1 < n && runes[i] == '/' && runes[i+1] == '*' {
			start := i
			i += 2
			closed := false
			for i < n {
				if i+1 < n && runes[i] == '*' && runes[i+1] == '/' {
					i += 2
					closed = true
					break
				}
				i++
			}
			if !closed {
				// Comment continues to next line
				newState.InMultilineComment = true
			}
			tokens = append(tokens, Token{
				Text: string(runes[start:i]),
				Kind: TokenComment,
			})
			continue
		}

		// Stack reference: @name or @name: method
		if runes[i] == '@' {
			start := i
			i++
			for i < n && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]) || runes[i] == '_') {
				i++
			}
			word := string(runes[start:i])
			if ualSpecialStacks[word] {
				tokens = append(tokens, Token{
					Text: word,
					Kind: TokenKeyword,
				})
			} else {
				tokens = append(tokens, Token{
					Text: word,
					Kind: TokenVariable,
				})
			}
			continue
		}

		// String literals
		if runes[i] == '"' {
			start := i
			i++
			for i < n && runes[i] != '"' {
				if runes[i] == '\\' && i+1 < n {
					i += 2
				} else {
					i++
				}
			}
			if i < n {
				i++ // closing quote
			}
			tokens = append(tokens, Token{
				Text: string(runes[start:i]),
				Kind: TokenString,
			})
			continue
		}

		// Numbers (including float with decimal and exponent)
		if unicode.IsDigit(runes[i]) || (runes[i] == '.' && i+1 < n && unicode.IsDigit(runes[i+1])) {
			start := i
			// Integer part
			for i < n && unicode.IsDigit(runes[i]) {
				i++
			}
			// Decimal part
			if i < n && runes[i] == '.' {
				i++
				for i < n && unicode.IsDigit(runes[i]) {
					i++
				}
			}
			// Exponent
			if i < n && (runes[i] == 'e' || runes[i] == 'E') {
				i++
				if i < n && (runes[i] == '+' || runes[i] == '-') {
					i++
				}
				for i < n && unicode.IsDigit(runes[i]) {
					i++
				}
			}
			tokens = append(tokens, Token{
				Text: string(runes[start:i]),
				Kind: TokenNumber,
			})
			continue
		}

		// Underscore as default case (_:) or identifier start
		if runes[i] == '_' {
			start := i
			i++
			// Check for more identifier chars (like __result_0__)
			for i < n && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]) || runes[i] == '_') {
				i++
			}
			word := string(runes[start:i])
			// Check if followed by : (default case in consider)
			if word == "_" && i < n && runes[i] == ':' {
				tokens = append(tokens, Token{
					Text: "_",
					Kind: TokenLabel,
				})
			} else {
				// Regular identifier starting with underscore
				tokens = append(tokens, Token{
					Text: word,
					Kind: TokenPlain,
				})
			}
			continue
		}

		// Identifiers and keywords
		if unicode.IsLetter(runes[i]) {
			start := i
			for i < n && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]) || runes[i] == '_') {
				i++
			}
			word := string(runes[start:i])

			// Check for colon suffix (push:value, status:ok, panic:"msg", etc.)
			hasColon := i < n && runes[i] == ':'

			// Check for function call syntax: word(
			isFunc := i < n && runes[i] == '('

			// Determine token type
			if ualKeywords[word] {
				tokens = append(tokens, Token{
					Text: word,
					Kind: TokenKeyword,
				})
			} else if ualTypes[word] {
				tokens = append(tokens, Token{
					Text: word,
					Kind: TokenKind,
				})
			} else if ualPerspectives[word] {
				tokens = append(tokens, Token{
					Text: word,
					Kind: TokenConstant,
				})
			} else if ualConstants[word] {
				// Check if it's a label in consider block (ok:, error:)
				if hasColon {
					tokens = append(tokens, Token{
						Text: word,
						Kind: TokenLabel,
					})
				} else {
					tokens = append(tokens, Token{
						Text: word,
						Kind: TokenConstant,
					})
				}
			} else if ualOperators[word] {
				tokens = append(tokens, Token{
					Text: word,
					Kind: TokenOperator,
				})
			} else if ualMathFuncs[word] {
				tokens = append(tokens, Token{
					Text: word,
					Kind: TokenFunction,
				})
			} else if isFunc {
				// User-defined function call
				tokens = append(tokens, Token{
					Text: word,
					Kind: TokenFunction,
				})
			} else if hasColon {
				// Label in consider block (success:, inner_ok:, etc.)
				// or operator with argument (push:42)
				if ualKeywords[word] || ualOperators[word] {
					tokens = append(tokens, Token{
						Text: word,
						Kind: TokenKeyword,
					})
				} else {
					tokens = append(tokens, Token{
						Text: word,
						Kind: TokenLabel,
					})
				}
			} else {
				tokens = append(tokens, Token{
					Text: word,
					Kind: TokenPlain,
				})
			}
			continue
		}

		// Binding syntax: |a, b| or ||
		if runes[i] == '|' {
			start := i
			i++
			// Check for empty bindings ||
			if i < n && runes[i] == '|' {
				i++
				tokens = append(tokens, Token{
					Text: string(runes[start:i]),
					Kind: TokenPunctuation,
				})
			} else {
				tokens = append(tokens, Token{
					Text: string(runes[start:i]),
					Kind: TokenPunctuation,
				})
			}
			continue
		}

		// Push shorthand: < (as in @stack < value)
		if runes[i] == '<' {
			// Check for <= first
			if i+1 < n && runes[i+1] == '=' {
				tokens = append(tokens, Token{
					Text: "<=",
					Kind: TokenOperator,
				})
				i += 2
				continue
			}
			tokens = append(tokens, Token{
				Text: "<",
				Kind: TokenOperator,
			})
			i++
			continue
		}

		// Multi-character operators
		if i+1 < n {
			twoChar := string(runes[i : i+2])
			switch twoChar {
			case ">=", "==", "!=", "&&", "||", "->":
				tokens = append(tokens, Token{
					Text: twoChar,
					Kind: TokenOperator,
				})
				i += 2
				continue
			}
		}

		// Single character operators/punctuation
		switch runes[i] {
		case '+', '-', '*', '/', '%', '>', '=', '!':
			tokens = append(tokens, Token{
				Text: string(runes[i]),
				Kind: TokenOperator,
			})
		case '(', ')', '{', '}', '[', ']', ',', ';', ':':
			tokens = append(tokens, Token{
				Text: string(runes[i]),
				Kind: TokenPunctuation,
			})
		case '.':
			// Check for .compute, .select, .consider or self.property
			if i+1 < n && unicode.IsLetter(runes[i+1]) {
				start := i
				i++
				for i < n && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]) || runes[i] == '_') {
					i++
				}
				word := string(runes[start:i])
				if word == ".compute" || word == ".select" || word == ".consider" {
					tokens = append(tokens, Token{
						Text: word,
						Kind: TokenKeyword,
					})
				} else {
					// This is likely self.property - highlight property as variable
					tokens = append(tokens, Token{
						Text: ".",
						Kind: TokenPunctuation,
					})
					tokens = append(tokens, Token{
						Text: word[1:], // property name without dot
						Kind: TokenVariable,
					})
				}
				continue
			}
			tokens = append(tokens, Token{
				Text: string(runes[i]),
				Kind: TokenPunctuation,
			})
		default:
			tokens = append(tokens, Token{
				Text: string(runes[i]),
				Kind: TokenPlain,
			})
		}
		i++
	}

	return tokens, newState
}
