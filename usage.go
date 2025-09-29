package main

import (
	"flag"
	"fmt"
	"os"
)

func usage() {
	fmt.Fprintln(os.Stdout, `
gas - A smart command runner for your shell

USAGE:
    # Run and save a command
    gas -run "npm test"

    # Add a labeled command without running it
    gas -add "make build" -label "build"

    # Run with environment variables
    gas -run "./deploy.sh" -env "ENV=staging DEBUG=true" -label "deploy-staging"

    # Run with interactive shell (loads .bashrc/.zshrc)
    gas -run "my_shell_function" -shell

    # Re-run last command
    gas

    # Browse and select from history
    gas -browse
    
    # Run a labeled command from anywhere
    gas -run build

ENVIRONMENT VARIABLES:
    SHELL or GAS_SHELL               Shell to use for commands
    EDITOR or GAS_EDITOR             Editor for command editing
    GAS_DB_PATH                      Custom database file path
    GAS_FZF_PREVIEW_CMD              Custom fzf preview command

For more information, visit: https://github.com/sisoe24/gas

COMMANDS:`)
	flag.PrintDefaults()
}
