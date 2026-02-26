package ui

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/stringdong/emu/internal/types"
	"golang.org/x/term"
)

var (
	bold      = color.New(color.Bold)
	boldRed   = color.New(color.Bold, color.FgRed)
	boldGreen = color.New(color.Bold, color.FgGreen)
	yellow    = color.New(color.FgYellow)
	green     = color.New(color.FgGreen)
	dim       = color.New(color.Faint)
	cyan      = color.New(color.FgCyan)
)

// StripANSI removes ANSI escape sequences from a string.
func StripANSI(s string) string {
	var result strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && !((s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= 'a' && s[j] <= 'z')) {
				j++
			}
			if j < len(s) {
				j++
			}
			i = j
		} else {
			result.WriteByte(s[i])
			i++
		}
	}
	return result.String()
}

func PrintError(msg string) {
	fmt.Fprintf(os.Stderr, "%s %s\n", boldRed.Sprint("Error:"), msg)
}

func PrintWarning(msg string) {
	fmt.Fprintf(os.Stderr, "%s %s\n", yellow.Sprint("Warning:"), msg)
}

func PrintSuccess(msg string) {
	boldGreen.Println(msg)
}

func PrintDim(msg string) {
	dim.Println(msg)
}

func PrintDeviceRule(serial, avdName string, index, total int) {
	label := fmt.Sprintf("%s (%s)  %s", bold.Sprint(serial), avdName, dim.Sprintf("[%d/%d]", index, total))
	width := 80
	if w, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 {
		width = w
	}
	plainLen := len(StripANSI(label))
	lineLen := (width - plainLen - 2) / 2
	if lineLen < 0 {
		lineLen = 0
	}
	line := strings.Repeat("─", lineLen)
	fmt.Println()
	cyan.Printf("%s %s %s\n", line, label, line)
}

func PrintSummary(succeeded, failed int) {
	parts := []string{boldGreen.Sprintf("%d succeeded", succeeded)}
	if failed > 0 {
		parts = append(parts, boldRed.Sprintf("%d failed", failed))
	}
	fmt.Println()
	fmt.Printf("%s %s\n", dim.Sprint("Summary:"), strings.Join(parts, ", "))
}

func newTable(headers ...string) table.Writer {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.SetStyle(table.StyleLight)
	t.Style().Options.DrawBorder = false
	t.Style().Options.SeparateRows = false
	t.Style().Options.SeparateColumns = true
	t.Style().Options.SeparateHeader = true

	row := make(table.Row, len(headers))
	for i, h := range headers {
		row[i] = bold.Sprint(h)
	}
	t.AppendHeader(row)
	return t
}

func PrintRunningTable(emulators []types.RunningEmulator) {
	t := newTable("#", "Serial", "AVD Name", "State")
	for i, emu := range emulators {
		t.AppendRow(table.Row{
			i + 1,
			yellow.Sprint(emu.Serial),
			emu.AvdName,
			green.Sprint(emu.State),
		})
	}
	fmt.Println()
	t.Render()
	fmt.Println()
}

func PrintAvdTable(avds []string, runningNames map[string]bool) {
	t := newTable("#", "AVD Name", "Status")
	for i, avd := range avds {
		status := dim.Sprint("- Stopped")
		if runningNames[avd] {
			status = green.Sprint("+ Running")
		}
		t.AppendRow(table.Row{i + 1, avd, status})
	}
	fmt.Println()
	t.Render()
	fmt.Println()
}

func PrintAppTable(apps []string, fgPackage string) {
	t := newTable("#", "Package Name", "")
	for i, pkg := range apps {
		marker := ""
		if pkg == fgPackage {
			marker = "*"
		}
		t.AppendRow(table.Row{i + 1, pkg, marker})
	}
	fmt.Println()
	t.Render()
	fmt.Println()
}
