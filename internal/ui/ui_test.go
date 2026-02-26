package ui

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/fatih/color"
	"github.com/stringdong/emu/internal/types"
)

func init() {
	// Disable color output in tests so we can capture and compare strings
	color.NoColor = true
}

func captureOutput(fn func()) string {
	old := os.Stdout
	oldErr := os.Stderr
	oldColorOut := color.Output
	oldColorErr := color.Error
	r, w, _ := os.Pipe()
	os.Stdout = w
	os.Stderr = w
	color.Output = w
	color.Error = w
	fn()
	w.Close()
	os.Stdout = old
	os.Stderr = oldErr
	color.Output = oldColorOut
	color.Error = oldColorErr
	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String()
}

func TestPrintError(t *testing.T) {
	output := captureOutput(func() {
		PrintError("something went wrong")
	})
	if !strings.Contains(output, "something went wrong") {
		t.Errorf("expected error message in output, got %q", output)
	}
	if !strings.Contains(output, "Error:") {
		t.Errorf("expected 'Error:' prefix, got %q", output)
	}
}

func TestPrintWarning(t *testing.T) {
	output := captureOutput(func() {
		PrintWarning("be careful")
	})
	if !strings.Contains(output, "be careful") {
		t.Errorf("expected warning message in output, got %q", output)
	}
}

func TestPrintSuccess(t *testing.T) {
	output := captureOutput(func() {
		PrintSuccess("all good")
	})
	if !strings.Contains(output, "all good") {
		t.Errorf("expected success message in output, got %q", output)
	}
}

func TestPrintDim(t *testing.T) {
	output := captureOutput(func() {
		PrintDim("quiet text")
	})
	if !strings.Contains(output, "quiet text") {
		t.Errorf("expected dim message in output, got %q", output)
	}
}

func TestPrintSummary(t *testing.T) {
	t.Run("success only", func(t *testing.T) {
		output := captureOutput(func() {
			PrintSummary(3, 0)
		})
		if !strings.Contains(output, "3 succeeded") {
			t.Errorf("expected '3 succeeded' in output, got %q", output)
		}
		if strings.Contains(output, "failed") {
			t.Error("should not contain 'failed' when failed=0")
		}
	})

	t.Run("with failures", func(t *testing.T) {
		output := captureOutput(func() {
			PrintSummary(2, 1)
		})
		if !strings.Contains(output, "2 succeeded") {
			t.Errorf("expected '2 succeeded', got %q", output)
		}
		if !strings.Contains(output, "1 failed") {
			t.Errorf("expected '1 failed', got %q", output)
		}
	})
}

func TestPrintRunningTable(t *testing.T) {
	output := captureOutput(func() {
		PrintRunningTable([]types.RunningEmulator{
			{Serial: "emulator-5554", State: "device", AvdName: "Pixel_7"},
			{Serial: "emulator-5556", State: "device", AvdName: "Pixel_9"},
		})
	})
	if !strings.Contains(output, "emulator-5554") {
		t.Error("expected emulator-5554 in output")
	}
	if !strings.Contains(output, "Pixel_9") {
		t.Error("expected Pixel_9 in output")
	}
}

func TestPrintAvdTable(t *testing.T) {
	output := captureOutput(func() {
		PrintAvdTable([]string{"Pixel_7", "Pixel_9"}, map[string]bool{"Pixel_7": true})
	})
	if !strings.Contains(output, "Pixel_7") {
		t.Error("expected Pixel_7 in output")
	}
	if !strings.Contains(output, "Running") {
		t.Error("expected 'Running' for Pixel_7")
	}
	if !strings.Contains(output, "Stopped") {
		t.Error("expected 'Stopped' for Pixel_9")
	}
}

func TestPrintAppTable(t *testing.T) {
	output := captureOutput(func() {
		PrintAppTable([]string{"com.example.app1", "com.example.app2"}, "com.example.app1")
	})
	if !strings.Contains(output, "com.example.app1") {
		t.Error("expected app1 in output")
	}
	if !strings.Contains(output, "*") {
		t.Error("expected foreground marker '*'")
	}
}

func TestPrintDeviceRule(t *testing.T) {
	output := captureOutput(func() {
		PrintDeviceRule("emulator-5554", "Pixel_7", 1, 2)
	})
	if !strings.Contains(output, "emulator-5554") {
		t.Errorf("expected serial in rule output, got %q", output)
	}
	if !strings.Contains(output, "Pixel_7") {
		t.Error("expected AVD name in rule output")
	}
	if !strings.Contains(output, "1/2") {
		t.Error("expected index in rule output")
	}
}

func TestPrintRunningTableEmpty(t *testing.T) {
	// Should not panic with empty list
	output := captureOutput(func() {
		PrintRunningTable(nil)
	})
	_ = output // Just verify no panic
}

func TestPrintAvdTableEmpty(t *testing.T) {
	output := captureOutput(func() {
		PrintAvdTable(nil, nil)
	})
	_ = output
}

func TestStripANSI(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"no ansi", "hello", "hello"},
		{"color code", "\x1b[31mred\x1b[0m", "red"},
		{"bold", "\x1b[1mbold\x1b[0m", "bold"},
		{"multiple", "\x1b[1m\x1b[31mhello\x1b[0m world", "hello world"},
		{"empty", "", ""},
		{"complex", "\x1b[38;5;196mcolor\x1b[0m", "color"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StripANSI(tt.input)
			if got != tt.want {
				t.Errorf("StripANSI(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
