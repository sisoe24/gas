package main_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// binaryName is the name of the compiled binary for our tests.
const binaryName = "grun_test_bin"

// TestMain builds grun.go once before tests run, then removes the binary afterward.
func TestMain(m *testing.M) {
	// 1. Build the CLI from grun.go into a test binary.
	buildCmd := exec.Command("go", "build", "-o", binaryName, "grun.go")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		fmt.Printf("Failed to build grun:\nError: %v\nOutput:\n%s\n", err, out)
		os.Exit(1)
	}

	// 2. Run all tests.
	code := m.Run()

	// 3. Clean up the test binary.
	_ = os.Remove(binaryName)

	os.Exit(code)
}

func TestIntegration(t *testing.T) {
	// Create a temporary directory just for this test run.
	testDir := t.TempDir()
	// Put a small Python script in there.
	pyFile := "script.py"
	pyCode := `#!/usr/bin/env python3
import sys
_, *args = sys.argv
print(f"Hello from python script! {args}")`
	if err := os.WriteFile(pyFile, []byte(pyCode), 0755); err != nil {
		t.Fatalf("Unable to write temp python script: %v", err)
	}

	// We’ll force `grun` to use our testDir for both temp storage and history:
	// so we don't pollute the user's real ~/.config/grun or /tmp directories.
	env := os.Environ()
	env = append(env,
		"GRUN_HISTORY_PATH="+filepath.Join(testDir, "test_history.json"),
		"GRUN_TEMP_DIR="+filepath.Join(testDir, "tempfiles"),
	)

	// Helper function to run "./grun_test_bin <args>" and return stdout/stderr.
	runGrun := func(args ...string) (string, error) {
		cmd := exec.Command("./"+binaryName, args...)
		cmd.Env = env
		var buf bytes.Buffer
		cmd.Stdout = &buf
		cmd.Stderr = &buf
		err := cmd.Run()
		return buf.String(), err
	}

	// 1) grun -run script.py
	out, err := runGrun("-run", pyFile)
	if err != nil {
		t.Fatalf("[1] Failed to run script.py: %v\nOutput:\n%s", err, out)
	}
	if !strings.Contains(out, "Hello from python script!") {
		t.Errorf("[1] Expected python script output, got:\n%s", out)
	}
	return

	// 1.2) TODO: grun -run 'script.py args'

	// 2) grun -run script.py -label scriptLabel
	out, err = runGrun("-run", pyFile, "-label", "scriptLabel")
	if err != nil {
		t.Fatalf("[2] Failed to run script.py with label: %v\nOutput:\n%s", err, out)
	}
	if !strings.Contains(out, "Hello from python script!") {
		t.Errorf("[2] Expected python script output, got:\n%s", out)
	}

	// 3) grun -run scriptLabel
	//    Re-run by label (should produce the same script output).
	out, err = runGrun("-run", "scriptLabel")
	if err != nil {
		t.Fatalf("[3] Failed to run script by label: %v\nOutput:\n%s", err, out)
	}
	if !strings.Contains(out, "Hello from python script!") {
		t.Errorf("[3] Expected python script output, got:\n%s", out)
	}

	// 4) grun -run "echo ShellCmd1"
	//    We'll just run a shell echo command to confirm shell usage.
	out, err = runGrun("-run", "echo ShellCmd1")
	if err != nil {
		t.Fatalf("[4] Failed to run shell command: %v\nOutput:\n%s", err, out)
	}
	if !strings.Contains(out, "ShellCmd1") {
		t.Errorf("[4] Expected 'ShellCmd1' in output, got:\n%s", out)
	}

	// 5) grun -run "echo ShellCmd2" -label shellLabel
	out, err = runGrun("-run", "echo ShellCmd2", "-label", "shellLabel")
	if err != nil {
		t.Fatalf("[5] Failed to run shell command with label: %v\nOutput:\n%s", err, out)
	}
	if !strings.Contains(out, "ShellCmd2") {
		t.Errorf("[5] Expected 'ShellCmd2' in output, got:\n%s", out)
	}

	// 6) grun -run shellLabel
	//    Re-run the shell command by label.
	out, err = runGrun("-run", "shellLabel")
	if err != nil {
		t.Fatalf("[6] Failed to run shell command by label: %v\nOutput:\n%s", err, out)
	}
	if !strings.Contains(out, "ShellCmd2") {
		t.Errorf("[6] Expected 'ShellCmd2' in output, got:\n%s", out)
	}

	// 7) grun
	//    Invoking grun with no arguments in the same directory should re-run the *last command*,
	//    which is "shellLabel" from step 6.
	//    So we expect to see "ShellCmd2" again.
	//    If you want it to re-run the python script from step 3,
	//    you’d have call -select and pick the command
	out, err = runGrun()
	if err != nil {
		t.Fatalf("[7] Failed to run grun with no args: %v\nOutput:\n%s", err, out)
	}
	if !strings.Contains(out, "ShellCmd2") {
		t.Errorf("[7] Expected 'ShellCmd2' in output, got:\n%s", out)
	}
}
