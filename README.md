# Command Crafter

Command Crafter is a command-line utility for creating and managing custom command wrappers. It allows you to scaffold reusable commands and organize project-specific actions using a familiar syntax across Linux, macOS, and Windows.

## Features

- Custom command creation via inline shell, Makefile, or YAML logic
- Operating system specific configuration support
- Dynamic command registration and execution
- Internal script management for complex automation
- Positional argument support ($1, $2, etc.)
- In-editor editing of scripts, shell commands, and sequences

## Prerequisites

- **Go**: Version 1.26 or higher
- **Make**: (Optional) For automated installation and building

## Installation

### 1. Clone the repository
```bash
git clone https://github.com/inadiooouuu/command-crafter.git
cd command-crafter
```

### 2. Build and Install
For global installation (recommended):
```bash
make install
```

For local build only:
```bash
make build-crafter
# or
go build -o crafter
```

## Deployment

To use `crafter` globally, ensure the binary is located in a directory included in your system's `PATH`.

### Unix-like systems (Linux, macOS)
The `make install` command moves the binary to `/usr/local/bin/`, creates `~/.crafter/bin`, and appends `~/.crafter/bin` to your shell profile (`~/.zshrc`, `~/.bashrc`, or `~/.profile`) so symlinked commands can be run directly without `crafter`.

If you installed manually or use a different shell, add `~/.crafter/bin` to the end of your `PATH`:
```bash
echo 'export PATH="$PATH:$HOME/.crafter/bin"' >> ~/.zshrc   # or ~/.bashrc
source ~/.zshrc
```

Verify installation:
```bash
crafter --help
```

### Windows
1. Move `crafter.exe` to a dedicated directory (e.g., `C:\tools`).
2. Add that directory and `%APPDATA%\crafter\bin` (for symlinked commands) to your system's `PATH` environment variable.

## Configuration

Command Crafter stores configuration and data in a dedicated directory. For detailed information on the directory layout, refer to [STRUCTURE.md](STRUCTURE.md).

- **Unix-like**: `~/.crafter`
- **Windows**: `%APPDATA%\crafter`

Inside this directory:
- `crafter.db`: Local SQLite database storing custom commands.
- `bin/`: Symlinks for standalone command execution (e.g. `tmux-dwifi`).
- `scripts/`: Internally managed worker scripts.
- `templates/`: Custom templates and resources.
- `crafter.log`: Application execution logs.

## Editing commands

`crafter edit <name>` opens a saved command in `$VISUAL`, `$EDITOR`, `nvim`, `nano`, or `vi`:

- `script` commands open `~/.crafter/scripts/<name>.sh`.
- `shell` commands open the command line.
- `sequence` commands open one step per line. Empty lines and `#` lines are ignored.

An empty result leaves the stored command unchanged.

## License

This project is licensed under the MIT License.
