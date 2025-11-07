# Notetaker

A fast, terminal-based note-taking application with tag-based search and autocomplete.

## Features

- **Quick Note Capture** - Jot down thoughts quickly with a simple text interface
- **Tag-Based Organization** - Organize notes with hashtags (e.g., `#bug`, `#idea`, `#todo`)
- **Smart Search** - Filter notes by multiple tags with AND logic
- **Autocomplete** - Tag autocomplete in both capture and search modes
- **Multi-Tag Support** - Search for notes with multiple tags (e.g., `#bug #performance`)
- **Mixed Queries** - Combine tags and text search (e.g., `#bug login error`)
- **Neovim Integration** - Press Enter on any search result to open it in a tmux floating window (or directly if not in tmux)
- **Fast & Lightweight** - Built with Go and Bubble Tea TUI framework

## Requirements

- Go 1.19 or higher
- Neovim (for editing notes from search results)
- tmux (optional, but recommended for floating window feature)

## Installation

### Option 1: Build and Install

```bash
# Build the application
./scripts/build.sh

# Install to your system
./scripts/install.sh
```

The install script will:
- Install to `/usr/local/bin` if run with sudo (system-wide)
- Install to `~/.local/bin` if run as regular user (user-local)
- Automatically check if the install directory is in your PATH

### Option 2: Manual Build

```bash
go build -o notetaker .
```

## Usage

### Starting the Application

```bash
notetaker
```

### Capture Mode (Default)

The application starts in capture mode where you can quickly jot down notes.

**Keyboard Shortcuts:**
- `ctrl+s` or `esc` - Save note and clear input
- `/` - Switch to search mode
- `ctrl+q` - Quit application

**Adding Tags:**
- Type `#` to trigger tag autocomplete
- Use `↑`/`↓` arrows to navigate suggestions
- Press `tab` to complete the tag
- Add multiple tags: `#bug #performance #ui`

**Example:**
```
Working on the login feature. Need to fix authentication bug.
#bug #authentication #urgent
```

### Search Mode

Press `/` to enter search mode and filter notes by tags or content.

**Keyboard Shortcuts:**
- `↑`/`↓` or `j`/`k` - Navigate results
- `enter` - Open selected note in Neovim (tmux popup if available, or direct)
- `esc` - Return to capture mode
- `ctrl+q` - Quit application

**Opening Notes in Neovim:**
- **In tmux**: Opens a floating popup window (90% width/height) with Neovim
  - Edit the note and close Neovim (`:q`) to return to notetaker
  - The notetaker app stays running - perfect for quick edits!
- **Outside tmux**: Opens Neovim directly, taking over the terminal
  - After closing Neovim, the notetaker app will exit

**Search Features:**
- **Single tag**: `#bug` - Find all notes with "bug" tag
- **Multiple tags**: `#bug #urgent` - Find notes with BOTH tags (AND logic)
- **Text search**: `login` - Find notes containing "login"
- **Mixed query**: `#bug login error` - Notes with "bug" tag AND containing "login error"

**Tag Autocomplete:**
- Type `#` to see all available tags
- Type `#bu` to filter tags starting with "bu"
- Press `tab` or `enter` to complete
- Add multiple tags with autocomplete for each

## Utility Scripts

The `/scripts` directory contains helper scripts for common tasks:

### build.sh

Builds the notetaker application with colored output and size information.

```bash
./scripts/build.sh
```

**Features:**
- Cleans old builds automatically
- Verbose compilation output
- Shows binary size after build
- Color-coded status messages
- Exits with proper error codes

**Output:**
- Binary created at: `./notetaker`
- Displays build status and file size

### install.sh

Installs the notetaker executable to your system.

```bash
# User-local install (recommended)
./scripts/install.sh

# System-wide install
sudo ./scripts/install.sh
```

**Features:**
- Smart install location detection
  - With sudo: `/usr/local/bin` (system-wide)
  - Without sudo: `~/.local/bin` (user-local)
- Creates install directory if needed
- Sets executable permissions
- Checks if install directory is in PATH
- Provides PATH configuration instructions if needed
- Shows uninstall instructions

**Prerequisites:**
- Binary must exist (run `./scripts/build.sh` first)

### run-tests.sh

Runs the unit test suite with colored output.

```bash
./scripts/run-tests.sh
```

**Features:**
- Runs all tests in `./notes/...` package
- Verbose test output
- Color-coded pass/fail status
- Exits with proper error codes for CI/CD

## Project Structure

```
notetaker/
├── main.go              # Application entry point
├── config/              # Configuration management
├── notes/               # Note storage and search logic
│   ├── note.go         # Note data structure
│   ├── parser.go       # Tag extraction
│   ├── search.go       # Filtering and search
│   └── storage.go      # File I/O operations
├── ui/                  # Terminal UI components
│   ├── model.go        # Main application model
│   ├── capture.go      # Note capture mode
│   ├── query.go        # Search mode
│   ├── autocomplete.go # Shared autocomplete logic
│   ├── ui.go           # Rendering
│   └── styles.go       # UI styling
└── scripts/             # Utility scripts
    ├── build.sh        # Build helper
    ├── install.sh      # Install helper
    └── run-tests.sh    # Test runner
```

## Development

### Running Tests

```bash
# Using the helper script
./scripts/run-tests.sh

# Or manually
go test ./... -v
```

### Building

```bash
# Using the helper script
./scripts/build.sh

# Or manually
go build -o notetaker .
```

### Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Bubbles](https://github.com/charmbracelet/bubbles) - TUI components
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Terminal styling

Install dependencies:
```bash
go mod download
```

## Storage

Notes are stored in: `~/.notetaker/notes.txt`

Each note is saved with:
- Timestamp
- Content (including hashtags)
- Extracted tags for fast filtering

## Tips

- Use consistent tag naming (lowercase recommended)
- Common tag examples: `#bug`, `#feature`, `#idea`, `#todo`, `#urgent`
- Autocomplete helps prevent creating duplicate tags with similar names
- Search with multiple tags to narrow down results quickly
- Mix tags and text search for powerful filtering

## License

[Your License Here]

## Contributing

[Your Contributing Guidelines Here]
