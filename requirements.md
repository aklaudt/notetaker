# Terminal Notes TUI - Project Specification

## Overview

A cross-platform terminal-based note-taking application built in Go. This is a quick-capture journal app where users can jot down thoughts with tags and later query notes by those tags. All interaction happens within a full-screen TUI (no CLI flags or arguments).

## Tech Stack

- **Language**: Go
- **TUI Framework**: bubbletea (Elm-inspired TUI framework)
- **UI Components**: bubbles (pre-built bubbletea components - textarea, text input, viewport)
- **Styling**: lipgloss (styling and layout)
- **Markdown Parsing**: goldmark or simple regex for tag extraction
- **Git Integration**: go-git (for future git sync feature)

## Core Functionality

### Storage Format

- Notes are stored in markdown files organized by month
- File naming: `YYYY-MM.md` (e.g., `2025-11.md`)
- Location: `./notes/` directory in the user's home folder or project root
- Each note includes:
  - Date heading (`## YYYY-MM-DD`)
  - Timestamp heading (`### HH:MM`)
  - Note content with inline tags (`#tagname`)

Example file structure:

```markdown
# November 2025

## 2025-11-05

### 14:30

Had a discussion with manager, want to look into implementing dynamic arrays for messaging schema #my_work_project

### 15:22

Need to review PR #204 before standup tomorrow #todo #code_review

## 2025-11-04

### 09:15

Interesting idea about caching layer from the architecture meeting #my_work_project #performance
```

### Tag Format

- Tags are inline in the note content
- Format: `#tagname` (hashtag followed by tag name, no spaces)
- Tags can contain underscores: `#my_project`
- Multiple tags per note are supported

## User Interface

### Application Modes

The TUI has two modes that users can switch between:

#### 1. Capture Mode (Default)

- This is the default mode when launching the application
- Presents a text input area where users can type notes
- Supports multi-line input
- User can type freely, including tags anywhere in the text
- After saving, the input clears and is ready for the next note

#### 2. Query Mode

- Activated by pressing `/` from Capture Mode
- Shows a tag input field at the top
- As user types a tag name, displays all notes containing that tag
- Shows results in a scrollable list with:
  - Timestamp (date and time)
  - Full note content
- Results are chronologically ordered (newest first)

### UI Layout

**Capture Mode:**

```
┌─────────────────────────────────────────┐
│ Quick Note                          [?] │
├─────────────────────────────────────────┤
│                                         │
│ > Type your note here...                │
│   Add tags with #tagname                │
│                                         │
│                                         │
│                                         │
├─────────────────────────────────────────┤
│ ctrl+s:save  /:search  q:quit           │
└─────────────────────────────────────────┘
```

**Query Mode:**

```
┌─────────────────────────────────────────┐
│ Search by Tag                       [?] │
├─────────────────────────────────────────┤
│ Tag: work_project___                    │
│                                         │
│ ┌─────────────────────────────────────┐ │
│ │ 2025-11-05 14:30                    │ │
│ │ Had a discussion with manager...    │ │
│ │                                     │ │
│ │ 2025-11-04 09:15                    │ │
│ │ Need to review architecture...      │ │
│ └─────────────────────────────────────┘ │
├─────────────────────────────────────────┤
│ esc:back  ↑↓:navigate  q:quit           │
└─────────────────────────────────────────┘
```

### Keybindings

**Capture Mode:**

- `ctrl+s` or `esc` - Save the current note and clear input
- `/` - Switch to Query Mode
- `q` or `ctrl+c` - Quit application

**Query Mode:**

- Type to filter by tag
- `↑` / `↓` or `j` / `k` - Navigate through results
- `esc` - Return to Capture Mode
- `q` or `ctrl+c` - Quit application

## Technical Implementation Details

### Project Structure

```
notes-app/
├── main.go                 # Entry point
├── go.mod                  # Go module file
├── go.sum                  # Dependencies
├── ui/
│   ├── model.go           # Main bubbletea model with state
│   ├── capture.go         # Capture mode view and update logic
│   ├── query.go           # Query mode view and update logic
│   └── styles.go          # Lipgloss styles
├── notes/
│   ├── storage.go         # File I/O operations
│   ├── parser.go          # Tag extraction and note parsing
│   └── note.go            # Note struct and related types
└── README.md
```

### Key Types and Structures

```go
// Note represents a single note entry
type Note struct {
    Content   string
    Tags      []string
    Timestamp time.Time
}

// Model is the main bubbletea model
type Model struct {
    mode        Mode // "capture" or "query"

    // Capture mode fields
    captureInput textarea.Model

    // Query mode fields
    queryInput   textinput.Model
    results      []Note
    viewport     viewport.Model
    cursor       int

    // Common
    width        int
    height       int
    err          error
}

type Mode int

const (
    CaptureMode Mode = iota
    QueryMode
)
```

### Bubbletea Implementation

The application follows the Elm architecture:

1. **Model** - Application state (see above)
2. **Update** - Handle messages (key presses, window resizes, etc.)
3. **View** - Render the UI based on current state

**Main update logic:**

- Switch on `model.mode` to route to the appropriate mode handler
- Handle mode switching (capture ↔ query)
- Handle input in each mode
- Save notes when ctrl+s pressed in capture mode
- Filter and display notes when tag typed in query mode

### File Operations

**Saving a note:**

1. Extract tags from the note content using regex: `#(\w+)`
2. Get current date and time
3. Determine the correct monthly file (`YYYY-MM.md`)
4. Create file if it doesn't exist, with month heading
5. Check if date heading (`## YYYY-MM-DD`) exists, create if not
6. Append timestamp heading (`### HH:MM`) and note content
7. Ensure proper newlines between entries

**Querying notes:**

1. Read all markdown files in the notes directory
2. Parse each file to extract notes with their timestamps
3. Filter notes that contain the specified tag
4. Return sorted list (newest first)

### Tag Parsing

- Use regex to find all tags: `#(\w+)`
- Tags are case-sensitive
- Store tags with the note for quick filtering

## Future Features (Not in MVP)

These features are mentioned for context but should NOT be implemented initially:

- Git sync automation
- Full-text search (beyond tags)
- Note editing after creation
- Wiki-style `[[links]]` between notes
- Export functionality
- Configuration file for customization
- Multiple notebook support

## Development Guidelines

1. **Start Simple**: Begin with capture mode and basic file saving
2. **Test Manually**: Since this is a TUI, manual testing in the terminal is essential
3. **Error Handling**: Gracefully handle file I/O errors, display errors in the UI
4. **Cross-platform**: Ensure file paths work on Windows, Mac, and Linux
5. **Performance**: Notes are text files; performance shouldn't be an issue for thousands of notes
6. **UX Polish**: Use lipgloss to make the UI clean and pleasant
7. **Keybindings**: Make them intuitive and show them in the status bar

## Success Criteria

The MVP is complete when:

1. ✅ User can launch the app and immediately start typing a note
2. ✅ User can save a note with tags (ctrl+s)
3. ✅ Notes are properly saved to monthly markdown files with timestamps
4. ✅ User can switch to query mode (/)
5. ✅ User can type a tag and see all matching notes
6. ✅ User can navigate query results
7. ✅ User can return to capture mode (esc)
8. ✅ Application compiles to a single binary
9. ✅ Works on Mac, Linux, and Windows

## Getting Started

1. Initialize Go module: `go mod init notes-app`
2. Install dependencies:

```bash
   go get github.com/charmbracelet/bubbletea
   go get github.com/charmbracelet/bubbles/textarea
   go get github.com/charmbracelet/bubbles/textinput
   go get github.com/charmbracelet/bubbles/viewport
   go get github.com/charmbracelet/lipgloss
```

3. Create the project structure as outlined above
4. Start with a minimal bubbletea app that can switch between two modes
5. Implement capture mode with file saving
6. Implement query mode with tag filtering
7. Polish the UI and keybindings
8. Test thoroughly in the terminal

## Notes for AI Agent

- Use idiomatic Go code
- Follow bubbletea best practices (functional updates, immutable state)
- Keep the code simple and readable
- Add comments for complex logic
- Use lipgloss for all styling (colors, borders, padding)
- Handle terminal resize events properly
- Ensure the notes directory is created if it doesn't exist
- Use proper error handling (don't panic, show errors in UI)
