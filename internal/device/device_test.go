package device

import (
	"errors"
	"testing"

	cliErrors "github.com/stringdong/emu/internal/errors"
)

func TestFindAvd(t *testing.T) {
	avds := []string{"Pixel_9", "pixel_3_API_28", "Tab", "tab"}
	if got, ok := findAvd(avds, "Pixel_9"); !ok || got != "Pixel_9" {
		t.Errorf("exact: %q %v", got, ok)
	}
	if got, ok := findAvd(avds, "PIXEL_3_api_28"); !ok || got != "pixel_3_API_28" {
		t.Errorf("case-insensitive unique: %q %v", got, ok)
	}
	if _, ok := findAvd(avds, "TAB"); ok {
		t.Error("ambiguous case-insensitive match must not resolve")
	}
	if got, ok := findAvd(avds, "Tab"); !ok || got != "Tab" {
		t.Errorf("exact beats ambiguity: %q %v", got, ok)
	}
	if _, ok := findAvd(avds, "nope"); ok {
		t.Error("unknown should not resolve")
	}
}

func TestForEachDeviceExitSemantics(t *testing.T) {
	boom := errors.New("boom")

	// Single device: the original error is returned as-is.
	if err := ForEachDevice([]string{"emulator-1"}, func(string) error { return boom }); !errors.Is(err, boom) {
		t.Errorf("single failure: got %v", err)
	}

	// Multi device: partial failure must produce a non-nil, silent error (exit code 1).
	err := ForEachDevice([]string{"emulator-1", "emulator-2"}, func(s string) error {
		if s == "emulator-2" {
			return boom
		}
		return nil
	})
	var cliErr *cliErrors.CliError
	if !errors.As(err, &cliErr) || !cliErr.Silent || cliErr.ExitCode != 1 {
		t.Errorf("multi partial failure: got %#v", err)
	}

	// Multi device, all succeed.
	if err := ForEachDevice([]string{"emulator-1", "emulator-2"}, func(string) error { return nil }); err != nil {
		t.Errorf("multi success: got %v", err)
	}
}
