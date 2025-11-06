# Terminal Notes TUI - Implementation Gameplan

## Phase 1: Foundation
1. **Set up project structure and dependencies**
   - Initialize Go module
   - Install bubbletea, bubbles, and lipgloss
   - Create directory structure: `ui/`, `notes/`, organize main.go

2. **Create core data types** (`notes/note.go`)
   - Define `Note` struct with Content, Tags, Timestamp
   - Define storage models

## Phase 2: Backend/Storage Layer
3. **Implement file I/O** (`notes/storage.go`)
   - Get user's notes directory (with fallback to project root)
   - Save notes to monthly markdown files (`YYYY-MM.md`)
   - Read and parse markdown files for querying
   - Create proper directory structure if missing

4. **Implement tag parsing** (`notes/parser.go`)
   - Extract tags using regex `#(\w+)`
   - Parse markdown files to build Note objects with timestamps

## Phase 3: UI Layer - Core Structure
5. **Create bubbletea model** (`ui/model.go`)
   - Define Model struct with mode, input fields, results, viewport
   - Set up basic window resize handling

6. **Implement Capture Mode** (`ui/capture.go`)
   - Textarea input for note taking
   - Ctrl+s to save notes
   - `/` to switch to query mode
   - q/ctrl+c to quit

7. **Implement Query Mode** (`ui/query.go`)
   - Text input for tag searching
   - Real-time filtering as user types
   - Viewport for scrolling results
   - Esc to return to capture mode
   - Up/Down or j/k navigation

## Phase 4: Polish & Integration
8. **Add styles and keybindings** (`ui/styles.go`)
   - Define colors, borders, padding using lipgloss
   - Create status bar showing available keybindings
   - Help menu (?)

9. **Create entry point** (`main.go`)
   - Initialize model and run bubbletea program

10. **End-to-end testing**
    - Test note creation and saving
    - Test file structure generation
    - Test tag querying and filtering
    - Test all keybindings
    - Test cross-platform compatibility (if possible)

## Key Implementation Notes
- **Dependencies**: bubbletea (framework), bubbles (textarea, textinput, viewport), lipgloss (styling)
- **File Format**: Monthly markdown files with date/time structure
- **State Management**: Switch between CaptureMode (iota=0) and QueryMode (iota=1)
- **Error Handling**: Display errors in UI, don't panic
- **Terminal Resize**: Handle gracefully with viewport
- **Tag Format**: `#tagname` (no spaces, underscores allowed)
