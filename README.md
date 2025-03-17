# grun

A lightweight CLI tool written in Go that manages temporary files and executes scripts based on language execution patterns.

## Table of Contents
- [grun](#grun)
  - [Table of Contents](#table-of-contents)
  - [Overview](#overview)
  - [Installation](#installation)
  - [Running Commands](#running-commands)
  - [Configuration](#configuration)
  - [Environment Variables](#environment-variables)
  - [Contributing](#contributing)
  - [License](#license)

---

## Overview

`grun` helps you quickly create and run code snippets or scripts in various languages. It detects a script’s extension (e.g. `.py`) and uses a configurable command (e.g. `python3 $file`) to run it. It also stores a **history** of executed commands, so you can re-run them or manage them interactively.

---

## Installation

1. **Clone or download** this repository.
2. **Build** the executable:
   ```bash
   go build -o grun grun.go
   ```
3. **(Optional) Move** the compiled binary into your PATH:
   ```bash
   mv grun /usr/local/bin/grun
   ```
4. **(Optional) Install** related tools for enhanced features:
   - [fzf](https://github.com/junegunn/fzf) for interactive selection.
   - [bat](https://github.com/sharkdp/bat) for file previews.

---

## Running Commands

* Run scripts or command shells

  ```bash
  # simple run a script
  grun -run main.py

  # when passing arguments, everything must be quoted
  grun -run 'main.py arg1 args2'

  # running a shell command
  grun -run ls

  # running a shell command with arguments
  grun -run 'ls -alt'

  # add -int (interactive) to source the shell config if running user function
  grun -run myfunc -int
  ```

  Every command above will save the current directory so you can just type `grun` again
  and re-run the latest command.

* **Labeling commands**

  You can label a command and execute it from every directory

  ```bash
  # label a command
  grun -run main.py -label "my-script"

  # same for shell commands
  grun -run "grc go test ./... -count 2" -label "gtest"

  # Later, you can re-run by label
  grun -run my-script
  ```

- **Creating new temp files**:
  ```bash
  grun -new go
  ```
  Generates a new `.go` file with a starter snippet (if configured) in the temp directory, then opens it in `$EDITOR`.
  

* **Select commands** from history (requires fzf atm)

   ```bash
   # Show all commands previously run in your current directory sorted by timestamp.
   grun -select

   # Lists commands from **all directories**, also sorted by timestamp 
   grun -history
   ```

## Configuration

- `grun` ships with a default `grun.json` config, but if you place a custom `grun.json` in `~/.config/grun/grun.json`, that takes precedence.

- **Sample config**:
  ```bash
  grun -sample-config
  ```
  This prints a JSON file showing how to map extensions to execution commands and define snippet templates. Modify as needed.

---

## Environment Variables

1. **`SHELL` or `GRUN_SHELL`**  
   - Determines which shell `grun` uses to run commands. For Unix-like systems, `SHELL` is typically set automatically. On Windows, set `GRUN_SHELL` to your preferred shell (e.g. `powershell.exe` or `pwsh`)
2. **`EDITOR`**  
   - Required to open new files in your default text editor.
3. **`GRUN_TEMP_DIR`**  
   - Overrides the default temporary directory specified in the config file.
4. **`GRUN_HISTORY_PATH`**  
   - Overrides the default history file path specified in the config file.

---

## Contributing

1. **Fork** the repo and create a feature branch.
2. Make changes.
3. Add or update unit tests in `grun_test.go`.
4. Submit a **Pull Request** for review.

To run tests locally:
```bash
go test -v -count 2 -shuffle on
```

---

## License

Copyright 2025 Virgil Sisoe

Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the “Software”), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED “AS IS”, WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.