# Changelog

All notable changes to bim will be documented in this file.

## [0.0.1] - 2025-12-11

Initial checkpoint release.

### bim (Text Editor)

#### Features
- Modal editing (Normal, Insert, Visual, Visual Line, Command modes)
- Vim-compatible keybindings (h/j/k/l, w/b/e, gg/G, etc.)
- Multiple buffer support with tab bar
- Syntax highlighting for: Go, Python, Bash, HTML, CSS, JavaScript, JSON, YAML, Markdown, Assembly, UAL
- Color schemes: monokai (default), solarized-dark, solarized-light, gruvbox, nord
- Search with `/` and `?`, navigation with `n`/`N`
- Basic undo/redo (full document snapshots)
- Line numbers (`:set nu` / `:set nonu`)
- File operations (`:w`, `:e`, `:q`, `:wq`)

#### Buffer Navigation
- `:bn`/`:bp` - next/previous buffer
- `:b N` - switch to buffer N
- `:b name` - switch by partial name match
- `:ls` - list buffers
- `gt`/`gT` - next/previous buffer (vim tab compat)
- `Ctrl+^` - alternate buffer
- `Ctrl+N`/`Ctrl+P` - next/previous buffer (bim extension)
- `Alt+1-9` - switch to buffer 1-9 (bim extension)

#### File Commands
- `:e filename` - open file
- `:e` - reload current file
- `:enew` - new empty buffer
- `:new [file]` - new buffer
- `:tabnew [file]` - new buffer (vim tab compat)

### bimt (Tiled Window Manager)

#### Features
- Tiled pane layout with horizontal/vertical splits
- Native editor integration (in-process bim)
- PTY-based terminal emulation
- Window manager mode (Alt+Space or F1)
- Pane navigation (h/j/k/l or arrows)
- Debug overlay (Alt+d)

### Known Limitations
- Undo system uses full document snapshots (memory-intensive for large files)
- No undo coalescing (each keystroke in insert mode is a separate undo state)
- No configuration file support
- No search across buffers
- Replace character (`r`) not fully implemented

### Technical Notes
- Written in Go 1.22
- Uses tcell for terminal handling
- Uses creack/pty for terminal emulation in bimt
- Uses hinshun/vt10x for terminal state parsing
