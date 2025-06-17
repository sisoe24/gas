package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGrunIntegration(t *testing.T) {
	// Create a temporary directory for this test
	testDir, err := os.MkdirTemp("", "grun_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(testDir)

	// Set up environment variables to use our test directory
	oldHome := os.Getenv("HOME")
	testHome := filepath.Join(testDir, "home")
	os.MkdirAll(testHome, 0755)
	os.Setenv("HOME", testHome)
	defer os.Setenv("HOME", oldHome)

	// Set environment variables for grun
	os.Setenv("GRUN_TEMP_DIR", filepath.Join(testDir, "temp"))
	os.Setenv("GRUN_HISTORY_PATH", filepath.Join(testDir, "grun_test.sqlite"))
	defer func() {
		os.Unsetenv("GRUN_TEMP_DIR")
		os.Unsetenv("GRUN_HISTORY_PATH")
	}()

	// Build the grun binary
	grunBinary := filepath.Join(testDir, "grun")
	if err := exec.Command("go", "build", "-o", grunBinary, ".").Run(); err != nil {
		t.Fatalf("Failed to build grun: %v", err)
	}

	// Create a test working directory
	workDir := filepath.Join(testDir, "workdir")
	if err := os.MkdirAll(workDir, 0755); err != nil {
		t.Fatalf("Failed to create work dir: %v", err)
	}

	// Helper function to run grun commands
	runGrun := func(args ...string) (string, string, error) {
		cmd := exec.Command(grunBinary, args...)
		cmd.Dir = workDir

		var stdout, stderr strings.Builder
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr

		err := cmd.Run()
		return stdout.String(), stderr.String(), err
	}

	t.Run("Add and run shell command", func(t *testing.T) {
		// Add a simple shell command
		stdout, stderr, err := runGrun("-add", "echo 'hello world'", "-label", "test-echo")
		if err != nil {
			t.Fatalf("Failed to add command: %v, stderr: %s", err, stderr)
		}

		if !strings.Contains(stdout, "Command added successfully") {
			t.Errorf("Expected success message, got: %s", stdout)
		}

		// Run the command by label
		stdout, stderr, err = runGrun("-run", "test-echo")
		if err != nil {
			t.Fatalf("Failed to run command by label: %v, stderr: %s", err, stderr)
		}

		if !strings.Contains(stdout, "hello world") {
			t.Errorf("Expected 'hello world' in output, got: %s", stdout)
		}
	})

	t.Run("Show last command", func(t *testing.T) {
		// Get the last command info
		stdout, stderr, err := runGrun("-last")
		if err != nil {
			t.Fatalf("Failed to get last command: %v, stderr: %s", err, stderr)
		}

		if !strings.Contains(stdout, "test-echo") {
			t.Errorf("Expected to see test-echo label in last command, got: %s", stdout)
		}

		if !strings.Contains(stdout, "echo 'hello world'") {
			t.Errorf("Expected to see command in last command output, got: %s", stdout)
		}
	})

	t.Run("Run command without arguments (last command)", func(t *testing.T) {
		// Running grun without arguments should execute the last command
		stdout, stderr, err := runGrun()
		if err != nil {
			t.Fatalf("Failed to run last command: %v, stderr: %s", err, stderr)
		}

		if !strings.Contains(stdout, "hello world") {
			t.Errorf("Expected 'hello world' in output when running last command, got: %s", stdout)
		}
	})

	t.Run("Add command with environment variables", func(t *testing.T) {
		// Add a command with environment variables
		stdout, stderr, err := runGrun("-add", "echo $TEST_VAR", "-env", "TEST_VAR=integration_test", "-label", "env-test")
		if err != nil {
			t.Fatalf("Failed to add command with env: %v, stderr: %s", err, stderr)
		}

		if !strings.Contains(stdout, "Command added successfully") {
			t.Errorf("Expected success message, got: %s", stdout)
		}

		// Run the command
		stdout, stderr, err = runGrun("-run", "env-test")
		if err != nil {
			t.Fatalf("Failed to run command with env: %v, stderr: %s", err, stderr)
		}

		if !strings.Contains(stdout, "integration_test") {
			t.Errorf("Expected 'integration_test' in output, got: %s", stdout)
		}
	})

	t.Run("Create and check temp file", func(t *testing.T) {
		// Check temp directory path
		stdout, stderr, err := runGrun("-tempdir")
		if err != nil {
			t.Fatalf("Failed to get tempdir: %v, stderr: %s", err, stderr)
		}

		expectedTempDir := filepath.Join(testDir, "temp")
		if !strings.Contains(stdout, expectedTempDir) {
			t.Errorf("Expected temp dir %s, got: %s", expectedTempDir, stdout)
		}

		// Verify temp directory exists
		if _, err := os.Stat(expectedTempDir); os.IsNotExist(err) {
			t.Errorf("Temp directory should exist: %s", expectedTempDir)
		}
	})

	t.Run("Database path", func(t *testing.T) {
		// Check database path
		stdout, stderr, err := runGrun("-db-path")
		if err != nil {
			t.Fatalf("Failed to get db path: %v, stderr: %s", err, stderr)
		}

		expectedDBPath := filepath.Join(testDir, "grun_test.sqlite")
		if !strings.Contains(stdout, expectedDBPath) {
			t.Errorf("Expected db path %s, got: %s", expectedDBPath, stdout)
		}

		// Verify database file exists
		if _, err := os.Stat(expectedDBPath); os.IsNotExist(err) {
			t.Errorf("Database file should exist: %s", expectedDBPath)
		}
	})

	t.Run("List languages", func(t *testing.T) {
		// List supported languages
		stdout, stderr, err := runGrun("-languages")
		if err != nil {
			t.Fatalf("Failed to list languages: %v, stderr: %s", err, stderr)
		}

		// Should contain some default languages from embedded config
		if !strings.Contains(stdout, "Ext.") || !strings.Contains(stdout, "Command") {
			t.Errorf("Expected language listing format, got: %s", stdout)
		}
	})

	t.Run("Clear directory history", func(t *testing.T) {

		// time.Sleep(1 * time.Second)
		// First, add a command to have something to clear
		runGrun("-add", "echo 'to be cleared'", "-label", "clear-test")

		// Verify it exists
		stdout, _, _ := runGrun("-last")
		if !strings.Contains(stdout, "clear-test") {
			t.Errorf("Command should exist before clearing")
		}

		// Clear directory history (automatically confirm with 'y')
		cmd := exec.Command(grunBinary, "-delete-dir")
		cmd.Dir = workDir
		cmd.Stdin = strings.NewReader("y\n")

		var stderr strings.Builder
		cmd.Stderr = &stderr

		if err := cmd.Run(); err != nil {
			t.Fatalf("Failed to clear directory history: %v, stderr: %s", err, stderr.String())
		}

		// Verify no commands exist in current directory
		_, _, err := runGrun("-last")
		if err == nil {
			t.Errorf("Expected error when no commands exist after clearing")
		}
	})

}
