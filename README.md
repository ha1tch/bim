# bim - A Vim-like Terminal Text Editor & Tiled Window Manager

**Version 0.0.1**

This project provides two related applications:

- **bim** - A modal text editor with vim-style keybindings
- **bimt** - A tiled terminal window manager

Both share common packages for syntax highlighting and terminal handling.

## Project Structure

```
bim/
├── cmd/
│   ├── bim/          # Text editor binary
│   └── bimt/        # Tile manager binary
├── editor/           # Editor package
├── highlight/        # Syntax highlighting package
├── tilemanager/      # Tile manager package
├── go.mod
├── Makefile
└── README.md
```

## Building

### Prerequisites

- Go 1.22 or later

### Build Commands

```bash
# Build both binaries
make

# Build only the editor
make bim

# Build only the tile manager
make bimt

# Clean build artifacts
make clean

# Install to GOPATH/bin
make install
```

## bim - Text Editor

A modal text editor inspired by vim, with syntax highlighting support.

### Features

- **Modal editing**: Normal, Insert, Visual, Command, and Search modes
- **Vim keybindings**: hjkl navigation, w/b word movement, text objects
- **Multiple buffers**: Open and switch between multiple files
- **Syntax highlighting**: Support for 16+ languages
- **Undo/redo**: Full undo history (100 states per buffer)
- **Search**: Incremental search with n/N navigation
- **Search and replace**: `:s/pattern/replacement/` command

### Usage

```bash
# Open a file
./bim filename.go

# Open multiple files
./bim file1.go file2.py file3.md
```

### Keybindings

#### Normal Mode

| Key | Action |
|-----|--------|
| h/j/k/l | Move cursor left/down/up/right |
| w/b/e | Word forward/backward/end |
| 0/$/^ | Line start/end/first non-blank |
| gg/G | Document start/end |
| i/I | Insert mode (at cursor/line start) |
| a/A | Append (after cursor/line end) |
| o/O | Open line below/above |
| v/V | Visual mode (character/line) |
| x | Delete character |
| dd | Delete line |
| yy | Yank line |
| p/P | Paste after/before |
| u | Undo |
| Ctrl+R | Redo |
| / | Search forward |
| ? | Search backward |
| n/N | Next/previous match |
| : | Command mode |
| gt/gT | Next/previous buffer (vim-style) |
| Ctrl+^ | Alternate buffer (last visited) |
| Ctrl+N/P | Next/previous buffer (bim extension) |
| Alt+1-9 | Switch to buffer N (bim extension) |

#### Command Mode

| Command | Action |
|---------|--------|
| :w | Save file |
| :q | Quit (fails if unsaved) |
| :q! | Force quit |
| :wq | Save and quit |
| :e file | Open file in new buffer |
| :e | Reload current file |
| :enew | New empty buffer |
| :new [file] | New buffer (optionally with file) |
| :tabnew [file] | New buffer (vim tab compat) |
| :bn/:bp | Next/previous buffer |
| :tabn/:tabp | Next/previous buffer (vim tab compat) |
| :b N | Switch to buffer N |
| :b name | Switch to buffer by name |
| :ls | List all buffers |
| :bd | Close current buffer |
| :set nu | Show line numbers |
| :set nonu | Hide line numbers |
| :syntax on/off | Toggle syntax highlighting |
| :colorscheme name | Change color scheme |
| :123 | Go to line 123 |
| :s/old/new/ | Replace first match on line |
| :s/old/new/g | Replace all matches on line |

### Supported Languages

- **Programming**: Go, Python, Ruby, Perl, Lua
- **Shell**: Bash, PowerShell
- **Data**: JSON, YAML, TOML, INI
- **Markup**: HTML, XML, Markdown, Dockerfile
- **Assembly**: Z80, x86/x64, ARM
- **DSL**: UAL (Universal Assembly Language)

### Color Schemes

- `default` - Standard colors
- `monokai` - Popular dark theme
- `solarized-dark` - Solarized dark variant

## bimt - Tiled Terminal Manager

A tiled window manager for terminal applications with pane splitting and navigation.

### Features

- **Pane management**: Split, close, and navigate between panes
- **Native editor integration**: Full bim editor runs directly in panes
- **Terminal emulation**: Full PTY-based terminal in each pane
- **Proportional resizing**: Maintains layout proportions on resize
- **Debug window**: Real-time pane coordinate display

### Usage

```bash
./bimt
```

### Keybindings

Press **Alt+Space** or **F1** to activate window manager mode, then:

| Key | Action |
|-----|--------|
| v | Split pane vertically (creates terminal) |
| s | Split pane horizontally (creates terminal) |
| t | New terminal in current pane |
| e | New native editor in current pane |
| E | Split pane with native editor |
| b | Spawn bim as subprocess (legacy) |
| h/j/k/l | Navigate left/down/up/right |
| Arrow keys | Navigate panes |
| c | Close current pane |
| w | Toggle debug window |
| Esc | Cancel |
| Ctrl+C | Quit |

## Packages

### highlight

Provides syntax highlighting infrastructure:

```go
import "github.com/ha1tch/bim/highlight"

// Detect language from filename
lang := highlight.DetectLanguage("main.go")

// Create highlighter with color scheme
scheme := highlight.GetScheme("monokai")
hl := highlight.NewHighlighter(lang, scheme)

// Highlight a line
tokens := hl.HighlightLine(lineNum, lineContent)
```

### editor

The text editor implementation as a reusable package:

```go
import "github.com/ha1tch/bim/editor"

// Create editor with tcell screen
ed := editor.New(screen)

// Open file
ed.OpenFile("main.go")

// Main loop
for ed.IsRunning() {
    ed.Draw()
    ev := screen.PollEvent()
    ed.HandleEvent(ev)
}
```

### tilemanager

The tiled window manager with native editor support:

```go
import "github.com/ha1tch/bim/tilemanager"

// Create manager
mgr := tilemanager.NewManager(screen)

// Add a pane with a terminal
term, _ := tilemanager.NewTerminalViewer("")
mgr.AddPane(term)

// Or add a native editor pane
editor := tilemanager.NewEditorViewer()
mgr.AddPane(editor)

// Or load a file directly into an editor pane
editorWithFile, _ := tilemanager.NewEditorViewerWithFile("main.go")
mgr.AddPane(editorWithFile)

// Main loop
for mgr.IsRunning() {
    mgr.Draw()
    ev := screen.PollEvent()
    mgr.HandleEvent(ev)
}
```

## Future Work

- More vim commands (registers, macros, text objects)
- Configuration file support
- Plugin system
- LSP integration
- Session persistence

## Author
Copyright (C)2025 haitch

h@ual.fi
https://oldbytes.space/@haitchfive

## License
Apache-2.0

https://github.com/ha1tch/bim?tab=Apache-2.0-1-ov-file

## Dependencies

- [tcell](https://github.com/gdamore/tcell) - Terminal handling
- [pty](https://github.com/creack/pty) - Pseudo-terminal support
- [vt10x](https://github.com/hinshun/vt10x) - Terminal emulation
