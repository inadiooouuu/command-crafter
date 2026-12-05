# Command Crafter

Command Crafter is a command-line utility for creating and managing custom command wrappers. It allows you to scaffold reusable commands and organize project-specific actions using a familiar syntax across Linux, macOS, and Windows.

## Features

- Custom command creation via inline shell, Makefile, or YAML logic
- Operating system specific configuration support
- Dynamic command registration and execution
- Internal script management for complex automation
- Positional argument support ($1, $2, etc.)

## Prerequisites

- **Go**: Version 1.23 or higher
- **Make**: (Optional) For automated installation and building

## Installation

### 1. Clone the repository
```bash
git clone https://github.com/Danni4421/command-crafter.git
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
The `make install` command moves the binary to `/usr/local/bin/`. You can verify it by running:
```bash
crafter --help
```

### Windows
1. Move `crafter.exe` to a dedicated directory (e.g., `C:\tools`).
2. Add that directory to your system's `PATH` environment variable.

## Configuration

Command Crafter stores configuration and data in a dedicated directory. For detailed information on the directory layout, refer to [STRUCTURE.md](STRUCTURE.md).

- **Unix-like**: `~/.crafter`
- **Windows**: `%APPDATA%\crafter`

Inside this directory:
- `commands/`: JSON definitions for custom commands.
- `scripts/`: Internally managed worker scripts.
- `templates/`: Custom templates and resources.
- `crafter.log`: Application execution logs.

## License

This project is licensed under the MIT License.
