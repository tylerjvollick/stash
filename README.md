# Stash

A fast, lightweight CLI tool for managing media files (photos and videos) on SD cards and external hard drives.

## Features

- **Smart Duplicate Detection**: Quickly identifies existing files using filename + size matching
- **Automatic Date Organization**: Organizes files into folders by creation date (YYYY_MM, YYYY/MM, etc.)
- **EXIF Support**: Reads creation dates from video/photo EXIF metadata
- **Progress Bars**: Visual feedback during file copying
- **Checksum Verification**: Optional SHA-256 verification after copying
- **Misplaced File Detection**: Find and reorganize files in wrong date folders
- **Cross-Platform**: Works on macOS, Windows, and Linux

## Installation

### Using Go

```bash
go install github.com/tylervollick/stash@latest
```

### From Source

```bash
git clone https://github.com/tylervollick/stash.git
cd stash
go build -o stash .
# Move to your PATH
sudo mv stash /usr/local/bin/
```

### Pre-built Binaries

Download the latest release from [GitHub Releases](https://github.com/tylervollick/stash/releases).

## Quick Start

### 1. Initialize Configuration

Navigate to your external drive and create a configuration:

```bash
cd /Volumes/MyExternalDrive
stash init
```

This will prompt you for:
- Media type name (e.g., "footage")
- File extensions to scan (e.g., `.MOV, .MP4`)
- Destination folder
- Folder structure pattern (e.g., `YYYY_MM`)

### 2. Scan and Copy Files

Plug in your SD card and run:

```bash
stash scan
```

Stash will:
1. Auto-detect your SD card
2. Scan for media files
3. Check for duplicates
4. Show you a summary
5. Prompt to copy new files
6. Optionally name an event folder

### 3. Organize Misplaced Files

If you have files in the wrong date folders:

```bash
stash comb
```

This will detect and move files to their correct date folders based on EXIF/creation dates.

## Usage

### Commands

#### `stash init`

Create a `.stash.yaml` configuration file in the current directory.

```bash
cd /Volumes/MyDrive
stash init
```

#### `stash scan [source]`

Scan for new media files and copy them to your destination.

```bash
# Auto-detect removable volumes
stash scan

# Or specify a source path
stash scan /Volumes/SD_CARD
```

**Example Output:**

```
Scanning /Volumes/SD_CARD...

══════════════════════════════════════════════════
Scan Complete
══════════════════════════════════════════════════
- 425 Files Scanned
- 125 New .MOV, .MP4 Files (32.2 GB)
- 52 Existing .MOV, .MP4 Files

? Copy 125 new files to /Volumes/MyDrive/footage? (y/N) y
? Name the event folder (optional, press Enter to skip): ski_trip

📁 Files will be copied to: /Volumes/MyDrive/footage/2026_01/ski_trip

? Proceed with copy? (Y/n) y

Copying files...
[1/125] Copying: IMG_1234.MOV
IMG_1234.MOV ━━━━━━━━━━━━━━━━━━━━━━━ 100% | 2.5 GB/2.5 GB

...

══════════════════════════════════════════════════
Copy Complete
══════════════════════════════════════════════════
✓ 125 files copied successfully

Run 'stash comb' to reorganize any misplaced files.
```

#### `stash comb`

Reorganize files that are in the wrong date folders.

```bash
stash comb
```

**Example Output:**

```
Scanning /Volumes/MyDrive/footage for misplaced files...

══════════════════════════════════════════════════════════════════════
Found 18 misplaced files based on creation dates:
══════════════════════════════════════════════════════════════════════

Move Plan:
  2025_12 → 2026_01
    IMG_1234.MOV
  2026_01/christmas → 2026_02
    VID_5678.MOV
  ... and 16 more files

⚠️  Warning: Moving files may break video project imports!

? Proceed with reorganization? (y/N) y

Moving files...
Moved 18/18 files...

══════════════════════════════════════════════════
Reorganization Complete
══════════════════════════════════════════════════
✓ Successfully moved 18 files
```

## Configuration

The `.stash.yaml` file defines how stash manages your media:

```yaml
version: 1

media_types:
  - name: "footage"
    extensions: [".MOV", ".mov", ".MP4", ".mp4"]
    destination: "/Volumes/MyDrive/footage"
    folder_structure: "YYYY_MM"  # or "YYYY/MM", "YYYY_MM_DD", "YYYY/MM/DD"
    allow_event_folder: true

options:
  skip_existing: true          # Don't copy duplicates
  verify_after_copy: true      # Verify with SHA-256 checksum
  preserve_timestamps: true    # Keep original file timestamps
  show_progress: true          # Show progress bars
```

### Folder Structure Patterns

- `YYYY_MM`: `2026_01/` (Recommended)
- `YYYY/MM`: `2026/01/`
- `YYYY_MM_DD`: `2026_01_15/`
- `YYYY/MM/DD`: `2026/01/15/`

## How It Works

### Duplicate Detection

Stash uses **filename + file size** for duplicate detection:

1. Builds an index of all files in your destination folder
2. For each source file, checks if a file with the same name and size exists
3. Only copies files that don't have matches

This is fast and 99.9% accurate for real-world use cases.

### Date Extraction

Stash extracts dates in this priority order:

1. **EXIF DateTimeOriginal** (most accurate for cameras)
2. File modification time
3. Current date (fallback)

### Checksum Verification

If enabled, stash calculates SHA-256 checksums for both source and destination files after copying to ensure data integrity.

## Example Workflow

### Scenario: Ski Trip Footage

1. **Take videos** with your camera (saved to SD card)

2. **Initialize stash** on your external drive:
   ```bash
   cd /Volumes/ExternalDrive
   stash init
   # Configure: footage, .MOV/.MP4, /Volumes/ExternalDrive/footage, YYYY_MM
   ```

3. **Plug in SD card** and scan:
   ```bash
   stash scan
   # Select SD card from list
   # Name event: ski_trip
   ```

4. **Files are copied** to:
   ```
   /Volumes/ExternalDrive/footage/2026_01/ski_trip/
   ```

5. **Later, if you find misplaced files**:
   ```bash
   stash comb
   ```

## Troubleshooting

### No volumes detected

- **macOS**: Check `/Volumes/` to ensure your SD card is mounted
- **Windows**: Check Drive Letters in File Explorer
- **Linux**: Check `/media/` or `/mnt/`

Or specify the source path manually:
```bash
stash scan /path/to/source
```

### Config not found

Make sure you're running commands from a directory containing `.stash.yaml` or a subdirectory of it. Stash walks up the directory tree to find the config.

```bash
cd /Volumes/MyDrive  # Where .stash.yaml lives
stash scan
```

### Permission denied errors

Ensure you have write permissions to the destination folder:

```bash
chmod -R u+w /Volumes/MyDrive/footage
```

## Development

### Building from Source

```bash
git clone https://github.com/tylervollick/stash.git
cd stash
go mod tidy
go build -o stash .
```

### Running Tests

```bash
go test ./...
```

## Roadmap

- [ ] Multiple media types in one config
- [ ] Dry-run mode (`--dry-run`)
- [ ] Resume interrupted copies
- [ ] Parallel copying for speed
- [ ] Windows/Linux volume detection improvements
- [ ] Database/index of copied files (SQLite)
- [ ] Undo last operation
- [ ] Smart event detection (group by time gaps)

## Contributing

Contributions are welcome! Please open an issue or PR.

## License

MIT License - see [LICENSE](LICENSE) for details.

## Author

Tyler Vollick ([@tylervollick](https://github.com/tylervollick))

---

**Made with ❤️ for managing camera footage without the hassle**
