package cmd

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	done := make(chan string)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.String()
	}()
	fn()
	w.Close()
	os.Stdout = old
	return <-done
}

func TestCompletionScripts(t *testing.T) {
	commands := []string{"create", "delete", "list", "start", "stop", "restart", "cold", "wipe", "screenshot", "install", "app", "toggle", "log", "doctor", "completion"}

	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		t.Run(shell, func(t *testing.T) {
			var runErr error
			out := captureStdout(t, func() {
				root := NewRootCmd()
				root.SetArgs([]string{"completion", shell})
				runErr = root.Execute()
			})
			if runErr != nil {
				t.Fatalf("completion %s failed: %v", shell, runErr)
			}
			if !strings.Contains(out, "emu") {
				t.Fatalf("%s completion output looks empty: %q", shell, out)
			}
		})
	}

	t.Run("dynamic completion lists all commands", func(t *testing.T) {
		var runErr error
		out := captureStdout(t, func() {
			root := NewRootCmd()
			root.SetArgs([]string{"__complete", ""})
			runErr = root.Execute()
		})
		if runErr != nil {
			t.Fatal(runErr)
		}
		for _, c := range commands {
			if !strings.Contains(out, c+"\t") {
				t.Errorf("__complete missing command %q", c)
			}
		}
	})

	t.Run("unsupported shell errors", func(t *testing.T) {
		root := NewRootCmd()
		root.SetArgs([]string{"completion", "tcsh"})
		if err := root.Execute(); err == nil {
			t.Fatal("expected error for unsupported shell")
		}
	})
}
