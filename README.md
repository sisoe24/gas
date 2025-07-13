# galias

A simple command runner that remembers what you've done before. Think of it like shell history, but smarter and tied to your current directory.

## What it does

`galias` helps you run commands and scripts without having to remember the exact syntax every time. It stores what you've run before, so you can just type `galias` to re-run your last command, or give commands labels to run them from anywhere.

It's particularly handy when you're jumping between different projects that all have their own build commands, test runners, or scripts.

## Features

- **Smart command history** - remembers commands per directory
- **Label commands** - give frequently used commands memorable names
- **Language detection** - automatically figures out how to run `.py`, `.go`, `.js` files, etc.
- **Quick temp files** - create and edit temporary scripts with starter code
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

**Create a quick temp file:**
```bash
galias -new py    # creates a Python file with a basic template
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

The tool automatically detects file extensions and knows how to run them. So `galias -run script.py` will use `python3`, `galias -run main.go` will use `go run`, etc.

## Configuration

`galias` works out of the box, but you can customize it by creating `~/.config/galias/galias.json`. 

To see what the config looks like:
```bash
galias -sample-config
```

This shows you how to add support for new languages or change how existing ones are executed.

## Other useful commands

```bash
galias -last              # show info about the last command
galias -edit              # edit a command in your $EDITOR
galias -languages         # list supported file types
galias -tempdir           # show where temp files are stored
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

3. **`GALIAS_TEMP_DIR`**  
   - Overrides the default temporary directory specified in the config file.

4. **`GALIAS_HISTORY_PATH`**  
   - Overrides the default history file path specified in the config file.

5. **`GALIAS_FZF_PREVIEW_CMD`**  
   - Custom preview command for fzf when browsing command history. The command data is passed as base64-encoded string to handle multiline content.
   - Default: `echo {2} | base64 -d`
   - If `bat` exists: `echo {2} | base64 -d | bat --language=yaml --color=always`
   
   > [!TIP]
   > Powershell: `$env:GALIAS_FZF_PREVIEW_CMD=(powershell -Command "[System.Text.Encoding]::UTF8.GetString([System.Convert]::FromBase64String('{2}'))")`
   > or use WSL: `wsl echo {2} | wsl base64 -d`

6. **`GALIAS_SCRIPT_PREVIEW_CMD`**  
   - Custom preview command for fzf when browsing temporary files.
   - Default: `cat {2}`
   - If `bat` exists: `bat {2} --color=always`

## Contributing

If you find bugs or want to add features, feel free to open an issue or submit a pull request. The code is pretty straightforward Go.

To run tests:
```bash
go test -v
```

## License

Copyright 2025 Virgil Sisoe

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the “Software”), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED “AS IS”, WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
