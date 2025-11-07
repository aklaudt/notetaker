# Integrated Search Guide

## Overview

Notekeeper now features an **integrated search system** built into the UI with:
- **Real-time fuzzy content search** using fzf in the background
- **Tag autocomplete dropdown** when typing `#`
- **Live filtering** as you type
- **No modal dialogs** - search happens in-place

## How to Use

### Opening Search Mode
1. From capture mode (where you write notes), press `/`
2. Search box opens at the top with an input field
3. Start typing to search

### Content Search (Free Text)
Search through the full content of all notes:

1. Press `/` to enter search mode
2. Type any keyword or phrase
3. Results filter in real-time as you type
4. Use arrow keys to navigate results
5. Press ESC to return to capture mode

**Examples:**
- Type "meeting" → finds all notes containing "meeting"
- Type "urgent" → finds all notes mentioning "urgent"
- Type "project idea" → finds notes with both words

### Tag Search with Autocomplete
Search for notes by tags with intelligent autocomplete and selection:

1. Press `/` to enter search mode
2. Type `#` to begin tag search
3. **Autocomplete dropdown appears** showing matching tags
4. Continue typing to filter tags (fuzzy matching)
5. Use arrow keys to navigate the dropdown
6. Press **Tab** or **Enter** to select the highlighted tag
7. Selected tag filters results in real-time

**Examples:**
- Type `#wo` → dropdown shows: `work`, `workshop`, `worked`
- Type `#proj` → dropdown shows: `project`, `my_project`, `proj_notes`
- Type `#` (just the hash) → shows all available tags
- Use ↑↓ to navigate, Tab or Enter to select

### Search Syntax

#### Free Text Search
```
meeting
urgent project
quick note
```

#### Tag Search
```
#work
#my_project
#urgent
```

#### Mixed Search
```
project #work
urgent #meeting #todo
```

When you include a `#`, the system:
1. Shows tag autocomplete dropdown
2. Filters notes by the selected tag
3. Additionally applies any free text search

## Features

### Real-Time Filtering
- Results update as you type each character
- No need to press Enter or click a button
- Instant feedback on available notes

### Smart Tag Autocomplete
- **Fuzzy matching** - "proj" finds "project", "my_project"
- **Prefix matching** - "wo" finds tags starting with "wo"
- **Case-insensitive** - type lowercase or uppercase
- **Shows all tags** when you type just `#`

### Background FZF Integration
- Uses fzf's powerful fuzzy matcher for content search
- Handles typos and partial matches gracefully
- No visible fzf window - works in the background
- Fast even with hundreds of notes

### Visual Indicators
- **Autocomplete dropdown** appears when typing `#`
- **Highlighted first match** in dropdown (ready to select)
- **Result count** shown as notes filter
- **Navigation hints** in status bar

## Navigation

### When autocomplete dropdown is visible:

| Key | Action |
|-----|--------|
| Type | Filter tag suggestions |
| ↑/↓ | Navigate through tags |
| Tab or Enter | Select highlighted tag |
| ESC | Close autocomplete dropdown |
| ctrl+q or ctrl+c | Quit application |

### When autocomplete is closed:

| Key | Action |
|-----|--------|
| Type | Search/filter |
| ↑/↓ or j/k | Navigate results |
| ESC | Exit search, return to capture |
| ctrl+q or ctrl+c | Quit application |

## Examples

### Find work-related notes
```
/
#work
```
Results: All notes tagged with "work"

### Find notes about meetings
```
/
meeting
```
Results: All notes containing "meeting" in any form

### Find urgent work items
```
/
#work urgent
```
Results: Notes tagged with "work" that also contain "urgent"

### Find project discussions
```
/
#proj
```
Results: All notes with tags starting with "proj"

## Search Behavior

### How Content Search Works
1. You type free text (without `#`)
2. fzf runs in background using extended search syntax
3. Results are filtered for notes matching any word
4. Case-insensitive matching

### How Tag Search Works
1. You type `#` followed by tag name
2. Autocomplete dropdown shows matching tags
3. Only notes with that tag are shown
4. Real-time as you type

### Combined Search
When you have both free text and tags:
1. Notes must have the selected tag AND
2. Notes must match the free text search

**Example:**
- Input: `project #work`
- Shows: Notes with tag "work" that also contain "project"

## Performance

- **Instant filtering** - no lag or delay
- **Background operation** - no blocking
- **Efficient memory** - notes cached in memory, not reloaded
- **Scales well** - handles thousands of notes

## Tips & Tricks

### Quick Tag Discovery
Type `#` alone to see all available tags

### Fuzzy Matching
- Don't need to type full tag name
- `#proj` finds `project` and `my_project`
- `#urg` finds `urgent` and `urgency`

### Wildcard-like Search
Type partial content:
- `proj` finds "project", "projects", "projection", "my_project_name"
- `meet` finds "meeting", "meetup", "meetings", "meet_logs"

### Multiple Word Search
Type multiple words for AND search:
- `meeting urgent` finds notes with both words
- `project deadline` finds notes about both

## Tag Autocomplete Control

**The autocomplete dropdown shows:**
- ➜ **Arrow indicator** for the currently selected tag
- List of matching tags (up to 5 visible)
- "... and N more" if there are additional tags
- Instructions: "(↑↓ navigate, tab/enter to select)"

**Keyboard controls:**
- **↑ / ↓** - Move selection up/down in the dropdown
- **Tab / Enter** - Select the currently highlighted tag and apply filter
- **ESC** - Close the autocomplete dropdown and stay in search mode
- **Type more** - Continue filtering the tag list as you type

**After selecting a tag:**
- The tag is inserted into your search query
- Results automatically filter to show notes with that tag
- Autocomplete dropdown closes
- You can continue typing to refine your search or add more criteria

## Common Issues

### Too many results?
- Be more specific with your search
- Use tags instead of free text
- Combine searches: add both tag and text

### Can't find a note?
- Check the exact spelling
- Try a partial match
- Use just the tag name

### Autocomplete dropdown not showing?
- Make sure you typed `#`
- Check that tags exist in your notes
- Try typing just `#` alone

## Advanced Usage

### Search Operators (from fzf)
Extended search syntax available in free text:
- `token` - match token
- `'token` - exact match
- `!token` - exclude token

Example:
```
project !urgent
```
Finds notes with "project" but NOT "urgent"
