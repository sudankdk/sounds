# Sound Player CLI

A simple, interactive CLI tool to play sound effects with auto-completion and a beautiful interface.

## Features

- 🎵 Play sound effects by name
- 🔍 Auto-complete for commands and sound names
- 📋 List all available sounds in a table
- 🎨 ASCII art banner and colored output
- 🔄 Interactive REPL mode
- 🛠️ Easy to install and use

## Installation

### Option 1: Pre-built Binary (Windows)

1. Download the latest `sound.exe` from the releases page (or build it yourself).
2. Create a directory for global binaries: `mkdir C:\bin`
3. Copy `sound.exe` to `C:\bin\sound.exe`
4. Add `C:\bin` to your PATH:
   - Open PowerShell as Administrator
   - Run: `[Environment]::SetEnvironmentVariable("Path", [Environment]::GetEnvironmentVariable("Path", "User") + ";C:\bin", "User")`
5. Restart PowerShell and run `sound` to start.

### Option 2: Build from Source

1. Clone the repository:
   ```bash
   git clone https://github.com/sudankdk/soundsoflife.git
   cd soundsoflife
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Build the binary:
   ```bash
   go build -o sound.exe main.go
   ```

4. (Optional) Install globally as above.

## Usage

Run `sound` to start the interactive CLI:

```
   _____                              __      ____     __
  / ___/  ____   __  __   ____   ____/ /     / __ \   / /  ____ _   __  __  ___    _____
  \__ \  / __ \ / / / /  / __ \ / __  /     / /_/ /  / /  / __ `/  / / / / / _ \  / ___/
 ___/ / / /_/ // /_/ /  / / / // /_/ /     / ____/  / /  / /_/ /  / /_/ / /  __/ / /
/____/  \____/ \__,_/  /_/ /_/ \__,_/     /_/      /_/   \__,_/   \__, /  \___/ /_/
                                                                 /____/

A simple CLI tool to play sound effects

sound>
```

### Commands

- `list` - Display all available sounds in a table.
- `play <name>` - Play a sound by name (use Tab for auto-complete).
- `help` - Show usage information.
- `exit` - Quit the program.

### Examples

```
sound> list
Available sounds:
┌─────┬─────────────────────────┐
│  #  │ Name                    │
├─────┼─────────────────────────┤
│  1  │ faaah                   │
│  2  │ let-her-go              │
└─────┴─────────────────────────┘

sound> play faaah
Playing: faaah
✓ Playback completed!

sound> exit
```

## Configuration

Sounds are loaded from `./workspace/sounds/` relative to the executable. Place your `.mp3` or `.wav` files there.

## Dependencies

- Go 1.19+
- External packages (installed via `go mod tidy`):
  - `github.com/c-bata/go-prompt` - Interactive prompt with auto-complete
  - `github.com/common-nighthawk/go-figure` - ASCII art
  - `github.com/fatih/color` - Colored output
  - `github.com/briandowns/spinner` - Loading spinner

## Development

To contribute:
1. Fork the repo
2. Make changes
3. Test with `go run main.go`
4. Submit a PR

## License

MIT License - feel free to use and modify!

## Author

sudankdk