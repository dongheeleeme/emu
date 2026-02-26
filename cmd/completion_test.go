package cmd

import (
	"strings"
	"testing"
)

func TestCompletionScripts(t *testing.T) {
	commands := []string{"create", "delete", "list", "start", "stop", "restart", "cold", "wipe", "screenshot", "install", "app", "toggle", "log", "doctor", "completion"}
	appCommands := []string{"current", "info", "list", "kill", "start", "restart", "clear", "clear-restart", "uninstall", "deep-link", "grant", "revoke"}

	t.Run("bash completion contains all commands", func(t *testing.T) {
		for _, cmd := range commands {
			if !strings.Contains(bashCompletion, cmd) {
				t.Errorf("bash completion missing command %q", cmd)
			}
		}
		for _, cmd := range appCommands {
			if !strings.Contains(bashCompletion, cmd) {
				t.Errorf("bash completion missing app command %q", cmd)
			}
		}
	})

	t.Run("zsh completion contains all commands", func(t *testing.T) {
		for _, cmd := range commands {
			if !strings.Contains(zshCompletion, cmd) {
				t.Errorf("zsh completion missing command %q", cmd)
			}
		}
	})

	t.Run("fish completion contains all commands", func(t *testing.T) {
		for _, cmd := range commands {
			if !strings.Contains(fishCompletion, cmd) {
				t.Errorf("fish completion missing command %q", cmd)
			}
		}
	})
}
