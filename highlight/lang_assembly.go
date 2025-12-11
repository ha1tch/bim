package highlight

import (
	"strings"
	"unicode"
)

// X86Assembly provides syntax highlighting for x86/x64 assembly
type X86Assembly struct {
	instructions []string
	registers    []string
	directives   []string
}

func (l *X86Assembly) Name() string {
	return "x86/x64 Assembly"
}

func (l *X86Assembly) Extensions() []string {
	return []string{".asm", ".s"}
}

func (l *X86Assembly) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	// Initialize instruction and register lists
	if l.instructions == nil {
		l.instructions = []string{
			// Data movement
			"mov", "movb", "movw", "movl", "movq", "lea", "push", "pop",
			// Arithmetic
			"add", "sub", "mul", "imul", "div", "idiv", "inc", "dec", "neg",
			"adc", "sbb",
			// Logical
			"and", "or", "xor", "not", "shl", "shr", "sal", "sar", "rol", "ror",
			"rcl", "rcr",
			// Comparison and testing
			"cmp", "test",
			// Control flow
			"jmp", "je", "jne", "jz", "jnz", "jg", "jge", "jl", "jle",
			"ja", "jae", "jb", "jbe", "call", "ret", "int", "iret",
			// String operations
			"movs", "movsb", "movsw", "movsd", "cmps", "scas", "lods", "stos",
			// Stack operations
			"pushf", "popf", "pusha", "popa", "enter", "leave",
			// System
			"syscall", "sysenter", "sysexit", "hlt", "nop",
		}

		l.registers = []string{
			// 64-bit
			"rax", "rbx", "rcx", "rdx", "rsi", "rdi", "rbp", "rsp",
			"r8", "r9", "r10", "r11", "r12", "r13", "r14", "r15",
			// 32-bit
			"eax", "ebx", "ecx", "edx", "esi", "edi", "ebp", "esp",
			"r8d", "r9d", "r10d", "r11d", "r12d", "r13d", "r14d", "r15d",
			// 16-bit
			"ax", "bx", "cx", "dx", "si", "di", "bp", "sp",
			"r8w", "r9w", "r10w", "r11w", "r12w", "r13w", "r14w", "r15w",
			// 8-bit
			"al", "bl", "cl", "dl", "ah", "bh", "ch", "dh",
			"sil", "dil", "bpl", "spl",
			"r8b", "r9b", "r10b", "r11b", "r12b", "r13b", "r14b", "r15b",
			// Segment registers
			"cs", "ds", "ss", "es", "fs", "gs",
			// Special
			"rip", "eip", "ip",
		}

		l.directives = []string{
			".section", ".text", ".data", ".bss", ".global", ".extern",
			".byte", ".word", ".long", ".quad", ".ascii", ".asciz",
			".align", ".org", ".equ", ".set",
			"section", "global", "extern", "db", "dw", "dd", "dq",
			"resb", "resw", "resd", "resq", "equ", "times",
		}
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

		// Comments (semicolon or # in AT&T syntax)
		if ch == ';' || ch == '#' {
			tokens = append(tokens, Token{
				Text: string(runes[i:]),
				Kind: TokenComment,
			})
			break
		}

		// Labels (identifier followed by colon)
		if i == 0 || (i > 0 && unicode.IsSpace(runes[i-1])) {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_' || runes[j] == '.') {
				j++
			}
			if j < len(runes) && runes[j] == ':' {
				tokens = append(tokens, Token{
					Text: string(runes[i : j+1]),
					Kind: TokenLabel,
				})
				i = j + 1
				continue
			}
		}

		// Numbers (hex, decimal, binary)
		if unicode.IsDigit(ch) || (ch == '0' && i+1 < len(runes) && (runes[i+1] == 'x' || runes[i+1] == 'b')) {
			j := i

			// Hexadecimal
			if ch == '0' && i+1 < len(runes) && runes[i+1] == 'x' {
				j += 2
				for j < len(runes) && IsHexDigit(runes[j]) {
					j++
				}
			} else if ch == '0' && i+1 < len(runes) && runes[i+1] == 'b' {
				// Binary
				j += 2
				for j < len(runes) && (runes[j] == '0' || runes[j] == '1') {
					j++
				}
			} else {
				// Decimal
				for j < len(runes) && unicode.IsDigit(runes[j]) {
					j++
				}
			}

			// Check for 'h' suffix (hex) or 'b' suffix (binary)
			if j < len(runes) && (runes[j] == 'h' || runes[j] == 'H' || runes[j] == 'b' || runes[j] == 'B') {
				j++
			}

			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenNumber,
			})
			i = j
			continue
		}

		// Hex numbers starting with $ (common in some assemblers)
		if ch == '$' && i+1 < len(runes) && IsHexDigit(runes[i+1]) {
			j := i + 1
			for j < len(runes) && IsHexDigit(runes[j]) {
				j++
			}
			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenNumber,
			})
			i = j
			continue
		}

		// String literals
		if ch == '"' || ch == '\'' {
			delimiter := ch
			j := i + 1
			for j < len(runes) && runes[j] != delimiter {
				if runes[j] == '\\' {
					j++
				}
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

		// Identifiers, instructions, registers, directives
		if unicode.IsLetter(ch) || ch == '.' || ch == '_' {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_' || runes[j] == '.') {
				j++
			}

			word := strings.ToLower(string(runes[i:j]))
			var tokenType TokenType

			if Contains(l.instructions, word) {
				tokenType = TokenKeyword
			} else if Contains(l.registers, word) {
				tokenType = TokenRegister
			} else if Contains(l.directives, word) || strings.HasPrefix(word, ".") {
				tokenType = TokenDirective
			} else {
				tokenType = TokenPlain
			}

			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: tokenType,
			})
			i = j
			continue
		}

		// Memory addressing brackets
		if ch == '[' || ch == ']' || ch == '(' || ch == ')' {
			tokens = append(tokens, Token{Text: string(ch), Kind: TokenPunctuation})
			i++
			continue
		}

		// Operators
		if ch == '+' || ch == '-' || ch == '*' || ch == '/' || ch == ',' {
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

// Z80Assembly provides syntax highlighting for Z80 assembly
type Z80Assembly struct {
	instructions []string
	registers    []string
	directives   []string
}

func (l *Z80Assembly) Name() string {
	return "Z80 Assembly"
}

func (l *Z80Assembly) Extensions() []string {
	return []string{".z80", ".asm"}
}

func (l *Z80Assembly) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	if l.instructions == nil {
		l.instructions = []string{
			// Load/store
			"ld", "ldi", "ldir", "ldd", "lddr",
			// Arithmetic
			"add", "adc", "sub", "sbc", "inc", "dec", "daa", "cpl", "neg",
			// Logical
			"and", "or", "xor", "cp", "bit", "set", "res",
			// Rotate/shift
			"rlca", "rla", "rrca", "rra", "rlc", "rl", "rrc", "rr", "sla", "sra", "srl",
			// Jump/call
			"jp", "jr", "call", "ret", "reti", "retn", "rst", "djnz",
			// Stack
			"push", "pop",
			// I/O
			"in", "out", "ini", "inir", "ind", "indr", "outi", "otir", "outd", "otdr",
			// Control
			"nop", "halt", "di", "ei", "im",
			// Exchange
			"ex", "exx",
		}

		l.registers = []string{
			"a", "b", "c", "d", "e", "h", "l",
			"af", "bc", "de", "hl", "sp", "ix", "iy",
			"i", "r",
			"af'", "bc'", "de'", "hl'",
		}

		l.directives = []string{
			"org", "equ", "db", "dw", "ds", "defb", "defw", "defs",
			"include", "end",
		}
	}

	tokens := []Token{}
	i := 0
	runes := []rune(line)

	for i < len(runes) {
		ch := runes[i]

		if unicode.IsSpace(ch) {
			tokens = append(tokens, Token{Text: string(ch), Kind: TokenPlain})
			i++
			continue
		}

		// Comments
		if ch == ';' {
			tokens = append(tokens, Token{
				Text: string(runes[i:]),
				Kind: TokenComment,
			})
			break
		}

		// Labels
		if i == 0 {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_') {
				j++
			}
			if j < len(runes) && runes[j] == ':' {
				tokens = append(tokens, Token{
					Text: string(runes[i : j+1]),
					Kind: TokenLabel,
				})
				i = j + 1
				continue
			}
		}

		// Numbers
		if unicode.IsDigit(ch) || ch == '$' || ch == '#' {
			j := i
			if ch == '$' || ch == '#' {
				j++
			}
			for j < len(runes) && IsHexDigit(runes[j]) {
				j++
			}
			tokens = append(tokens, Token{
				Text: string(runes[i:j]),
				Kind: TokenNumber,
			})
			i = j
			continue
		}

		// Identifiers
		if unicode.IsLetter(ch) || ch == '_' {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_' || runes[j] == '\'') {
				j++
			}

			word := strings.ToLower(string(runes[i:j]))
			var tokenType TokenType

			if Contains(l.instructions, word) {
				tokenType = TokenKeyword
			} else if Contains(l.registers, word) {
				tokenType = TokenRegister
			} else if Contains(l.directives, word) {
				tokenType = TokenDirective
			} else {
				tokenType = TokenPlain
			}

			tokens = append(tokens, Token{Text: string(runes[i:j]), Kind: tokenType})
			i = j
			continue
		}

		// Punctuation
		if ch == '(' || ch == ')' || ch == '[' || ch == ']' || ch == ',' {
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

// ARMAssembly provides syntax highlighting for ARM assembly
type ARMAssembly struct {
	instructions []string
	registers    []string
	directives   []string
}

func (l *ARMAssembly) Name() string {
	return "ARM Assembly"
}

func (l *ARMAssembly) Extensions() []string {
	return []string{".s", ".S"}
}

func (l *ARMAssembly) Highlight(line string, state *State) ([]Token, *State) {
	if state == nil {
		state = NewState()
	}

	if l.instructions == nil {
		l.instructions = []string{
			// Data processing
			"mov", "mvn", "add", "sub", "adc", "sbc", "rsb", "rsc",
			"and", "orr", "eor", "bic", "cmp", "cmn", "tst", "teq",
			"lsl", "lsr", "asr", "ror", "rrx",
			// Multiply
			"mul", "mla", "umull", "umlal", "smull", "smlal",
			// Load/store
			"ldr", "ldrb", "ldrh", "ldrsb", "ldrsh", "str", "strb", "strh",
			"ldm", "stm", "ldmia", "ldmib", "ldmda", "ldmdb",
			"stmia", "stmib", "stmda", "stmdb",
			"push", "pop",
			// Branch
			"b", "bl", "bx", "blx", "bne", "beq", "bgt", "blt", "bge", "ble",
			// System
			"swi", "svc", "nop", "wfi", "wfe", "sev",
		}

		l.registers = []string{
			"r0", "r1", "r2", "r3", "r4", "r5", "r6", "r7",
			"r8", "r9", "r10", "r11", "r12", "r13", "r14", "r15",
			"sp", "lr", "pc", "fp",
			"cpsr", "spsr",
		}

		l.directives = []string{
			".global", ".text", ".data", ".bss", ".word", ".byte", ".short",
			".ascii", ".asciz", ".align", ".section", ".org",
		}
	}

	tokens := []Token{}
	i := 0
	runes := []rune(line)

	for i < len(runes) {
		ch := runes[i]

		if unicode.IsSpace(ch) {
			tokens = append(tokens, Token{Text: string(ch), Kind: TokenPlain})
			i++
			continue
		}

		// Comments (@ or ; in ARM)
		if ch == '@' || ch == ';' {
			tokens = append(tokens, Token{
				Text: string(runes[i:]),
				Kind: TokenComment,
			})
			break
		}

		// Labels
		if i == 0 {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_') {
				j++
			}
			if j < len(runes) && runes[j] == ':' {
				tokens = append(tokens, Token{
					Text: string(runes[i : j+1]),
					Kind: TokenLabel,
				})
				i = j + 1
				continue
			}
		}

		// Numbers
		if unicode.IsDigit(ch) || ch == '#' {
			j := i
			if ch == '#' {
				j++
			}
			if j < len(runes) && runes[j] == '0' && j+1 < len(runes) && runes[j+1] == 'x' {
				j += 2
				for j < len(runes) && IsHexDigit(runes[j]) {
					j++
				}
			} else {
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

		// Identifiers
		if unicode.IsLetter(ch) || ch == '.' || ch == '_' {
			j := i
			for j < len(runes) && (unicode.IsLetter(runes[j]) || unicode.IsDigit(runes[j]) || runes[j] == '_' || runes[j] == '.') {
				j++
			}

			word := strings.ToLower(string(runes[i:j]))
			var tokenType TokenType

			if Contains(l.instructions, word) {
				tokenType = TokenKeyword
			} else if Contains(l.registers, word) {
				tokenType = TokenRegister
			} else if Contains(l.directives, word) {
				tokenType = TokenDirective
			} else {
				tokenType = TokenPlain
			}

			tokens = append(tokens, Token{Text: string(runes[i:j]), Kind: tokenType})
			i = j
			continue
		}

		// Punctuation
		if ch == '[' || ch == ']' || ch == ',' || ch == '!' || ch == '{' || ch == '}' {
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
