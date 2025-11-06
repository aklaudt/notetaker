# Notekeeper Configuration

Notekeeper supports configuration through a `.notekeeper.toml` file located in the root directory where you run the application.

## Configuration File

Create a `.notekeeper.toml` file in your project root to customize the application behavior.

### Configuration Options

#### `notes_path` (string)
- **Description**: The directory where notes will be saved
- **Default**: `~/notes`
- **Supports**: Home directory expansion with `~`
- **Example**: `~/my-notes` or `/absolute/path/to/notes`

### Example Configuration File

```toml
# Notekeeper Configuration
# Path where notes will be stored (supports ~ for home directory)
notes_path = "~/notes"
```

## File Locations

- **Example config**: `.notekeeper.example.toml` - Use this as a template
- **Active config**: `.notekeeper.toml` - Copy from example and customize

## Path Expansion

Paths support `~` for home directory expansion:
- `~/notes` → `/home/username/notes`
- `~/Documents/notes` → `/home/username/Documents/notes`

## Default Behavior

If no `.notekeeper.toml` file is found, the application will:
1. Use default configuration values
2. Default to `~/notes` directory for storing notes
3. Create the directory if it doesn't exist

## Setup Instructions

1. Copy the example configuration:
   ```bash
   cp .notekeeper.example.toml .notekeeper.toml
   ```

2. Edit `.notekeeper.toml` and set your preferred notes path

3. Run notekeeper:
   ```bash
   ./notetaker
   ```

The application will automatically load and use your configuration.
