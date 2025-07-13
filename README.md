# galias

A simple command runner that remembers what you've done before. Think of it like shell history, but smarter and tied to your current directory.

## What it does

`galias` helps you run commands and scripts without having to remember the exact syntax every time. It stores what you've run before, so you can just type `galias` to re-run your last command, or give commands labels to run them from anywhere.

It's particularly handy when you're jumping between different projects that all have their own build commands, test runners, or scripts.

## Features

- **Smart command history** - remembers commands per directory
- **Label commands** - give frequently used commands memorable names
- **Interactive selection** - browse your command history with fzf
- **Environment variables** - save environment settings with commands

## Installation

```bash
go install github.com/sisoe24/galias@latest
```

Optional but recommended:
- [fzf](https://github.com/junegunn/fzf) for the interactive menus
- [bat](https://github.com/sharkdp/bat) for pretty file previews

## Basic usage

**Run a command and remember it:**
```bash
galias -run "npm test"
```

**Re-run the last command in this directory:**
```bash
galias
```

**Give a command a label so you can run it from anywhere:**
```bash
galias -run "go test ./..." -label "test-all"
galias -run test-all  # runs from any directory
```

**Browse and pick from your history:**
```bash
galias -select    # commands from current directory
galias -history   # commands from all directories
```

## Examples

Some real-world usage patterns:

```bash
# Set up a build command with a label
galias -run "make build && make test" -label "build-test"

# Run a script with specific environment variables
galias -run ./deploy.sh -env "ENV=staging" -label "deploy-staging"

# Run with interactive shell (loads your .bashrc|.zshrc, etc..)
galias -run myfunction -int

# Just run a one-off command
galias -run "find . -name '*.go' | xargs wc -l"

# Later, just type galias to repeat the last command
galias
```

## Other useful commands

```bash
galias -last              # show info about the last command
galias -edit              # edit a command in your $EDITOR
galias -clear-dir         # delete command history for current directory
galias -db-path           # show where the history database is stored
```

## Environment Variables

1. **`SHELL` or `GALIAS_SHELL`**  
   - Determines which shell `galias` uses to run commands. For Unix-like systems, `SHELL` is typically set automatically. On Windows, set `GALIAS_SHELL` to your preferred shell (e.g. `powershell.exe` or `pwsh`)

   > [!TIP]
   > Powershell: `$env:GALIAS_SHELL=(Get-Process -Id $PID).path`

2. **`EDITOR`** or `GALIAS_EDITOR`
   - Required to open new files in your default text editor. For Unix-like systems, `SHELL` is typically set automatically. On Windows, set `GALIAS_SHELL` to your preferred editor.

3. **`GALIAS_HISTORY_PATH`**  
   - Overrides the default history file path specified in the config file.

4. **`GALIAS_FZF_PREVIEW_CMD`**  
   - Custom preview command for fzf when browsing command history. The command data is passed as base64-encoded string to handle multiline content.
   - Default: `echo {2} | base64 -d`
   - If `bat` exists: `echo {2} | base64 -d | bat --language=yaml --color=always`
   
   > [!TIP]
   > Powershell: `$env:GALIAS_FZF_PREVIEW_CMD=(powershell -Command "[System.Text.Encoding]::UTF8.GetString([System.Convert]::FromBase64String('{2}'))")`
   > or use WSL: `wsl echo {2} | wsl base64 -d`

5. **`GALIAS_SCRIPT_PREVIEW_CMD`**  
   - Custom preview command for fzf when browsing temporary files.
   - Default: `cat {2}`
   - If `bat` exists: `bat {2} --color=always`

## Contributing

If you find bugs or want to add features, feel free to open an issue or submit a pull request. The code is pretty straightforward Go.

To run tests:
```bash
go test -v
```
