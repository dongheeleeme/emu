package exec

import (
	goerrors "errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	cliErrors "github.com/stringdong/emu/internal/errors"
)

func TestRun(t *testing.T) {
	t.Run("captures stdout", func(t *testing.T) {
		result, err := Run([]string{"echo", "hello"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if strings.TrimSpace(result.Stdout) != "hello" {
			t.Errorf("expected 'hello', got %q", result.Stdout)
		}
		if result.ReturnCode != 0 {
			t.Errorf("expected return code 0, got %d", result.ReturnCode)
		}
	})

	t.Run("captures stderr", func(t *testing.T) {
		result, err := Run([]string{"bash", "-c", "echo err >&2"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(result.Stderr, "err") {
			t.Errorf("expected stderr to contain 'err', got %q", result.Stderr)
		}
	})

	t.Run("non-zero exit code is not an error", func(t *testing.T) {
		result, err := Run([]string{"bash", "-c", "exit 42"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.ReturnCode != 42 {
			t.Errorf("expected return code 42, got %d", result.ReturnCode)
		}
	})

	t.Run("command not found", func(t *testing.T) {
		_, err := Run([]string{"nonexistent_command_xyz"})
		if err == nil {
			t.Fatal("expected error for missing command")
		}
		var cliErr *cliErrors.CliError
		if !goerrors.As(err, &cliErr) {
			t.Fatalf("expected CliError, got %T", err)
		}
		if !strings.Contains(cliErr.Message, "not found") {
			t.Errorf("expected 'not found' in message, got %q", cliErr.Message)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		_, err := Run([]string{"sleep", "10"}, WithTimeout(100))
		if err == nil {
			t.Fatal("expected timeout error")
		}
		var cliErr *cliErrors.CliError
		if !goerrors.As(err, &cliErr) {
			t.Fatalf("expected CliError, got %T", err)
		}
		if !strings.Contains(cliErr.Message, "timed out") {
			t.Errorf("expected 'timed out' in message, got %q", cliErr.Message)
		}
	})

	t.Run("empty command", func(t *testing.T) {
		_, err := Run([]string{})
		if err == nil {
			t.Fatal("expected error for empty command")
		}
	})
}

func TestRunWithStdin(t *testing.T) {
	t.Run("passes stdin data", func(t *testing.T) {
		result, err := RunWithStdin([]string{"cat"}, "hello from stdin")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if strings.TrimSpace(result.Stdout) != "hello from stdin" {
			t.Errorf("expected 'hello from stdin', got %q", result.Stdout)
		}
	})

	t.Run("default timeout is 30s", func(t *testing.T) {
		// Just verify it doesn't panic/error with a quick command
		_, err := RunWithStdin([]string{"cat"}, "test")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestWithTimeout(t *testing.T) {
	opts := RunOptions{TimeoutMs: 10000}
	WithTimeout(5000)(&opts)
	if opts.TimeoutMs != 5000 {
		t.Errorf("expected 5000, got %d", opts.TimeoutMs)
	}
}

func TestWithInheritStdio(t *testing.T) {
	opts := RunOptions{Capture: true}
	WithInheritStdio()(&opts)
	if opts.Capture {
		t.Error("expected Capture to be false")
	}
}

func TestSpawnDetachedReportsEarlyExitAndLog(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sh")
	}
	logPath := filepath.Join(t.TempDir(), "spawn.log")
	done, err := SpawnDetached("sh", []string{"-c", "echo launch-failed >&2; exit 3"}, logPath)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case exitErr := <-done:
		if exitErr == nil {
			t.Error("expected non-nil exit error for exit 3")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("process exit not reported")
	}
	data, _ := os.ReadFile(logPath)
	if !strings.Contains(string(data), "launch-failed") {
		t.Errorf("stderr not captured in log: %q", data)
	}
}

func TestSpawnDetachedMissingBinary(t *testing.T) {
	if _, err := SpawnDetached("/definitely/not/a/binary", nil, ""); err == nil {
		t.Error("expected error for missing binary")
	}
}
