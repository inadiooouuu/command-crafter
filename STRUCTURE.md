# Storage Structure

This document describes the organization of the data and configuration files used by Command Crafter.

## Configuration Directory

Command Crafter maintains all state and configuration in a persistent directory:

- **Unix-like (Linux/macOS)**: `~/.crafter`
- **Windows**: `%APPDATA%\crafter`

## Directory Layout

The base directory contains the following subdirectories and files:

| Path | Description |
| :--- | :--- |
| `commands/` | JSON definitions for registered commands. |
| `scripts/` | Managed shell scripts imported via the `--file` flag. |
| `templates/` | Custom templates and shared resources. |
| `crafter.log` | Persistent log file for auditing and debugging. |

### Commands Directory

Standard command definitions are stored as JSON files within this directory. Each file contains:
- Command name and description
- Execution strategy (shell, script, or sequence)
- Defined execution steps

### Scripts Directory

When creating a command using the `--file` flag, Command Crafter **copies** the script into this directory (`scripts/`). This is the primary location for all complex logic used by your commands. You should manage your custom logic files here to keep your project directories clean.

### Templates Directory

This directory is provided for users to store custom boilerplate, configuration templates, or static assets required by their custom commands.

---
*Back to [README.md](README.md)*
