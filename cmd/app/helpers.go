package app

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/fatih/color"
	cliErrors "github.com/stringdong/emu/internal/errors"
	"github.com/stringdong/emu/internal/exec"
	"github.com/stringdong/emu/internal/prompt"
	"github.com/stringdong/emu/internal/sdk"
	"github.com/stringdong/emu/internal/types"
	"github.com/stringdong/emu/internal/ui"
)

func GetForegroundApp(serial string) *types.ForegroundApp {
	adb, err := sdk.GetAdbBin()
	if err != nil {
		return nil
	}
	result, err := exec.Run([]string{adb, "-s", serial, "shell", "dumpsys", "window", "displays"}, exec.WithTimeout(10000))
	if err != nil || result.ReturnCode != 0 {
		return nil
	}

	re := regexp.MustCompile(`([\w.]+)/([\w.]+)`)
	for _, line := range strings.Split(result.Stdout, "\n") {
		if strings.Contains(line, "mCurrentFocus") || strings.Contains(line, "mFocusedApp") {
			m := re.FindStringSubmatch(line)
			if m != nil {
				return &types.ForegroundApp{Package: m[1], Activity: m[2]}
			}
		}
	}
	return nil
}

func IsSystemLauncher(pkg string) bool {
	patterns := []string{
		"launcher", "home", "com.android.systemui",
		"com.google.android.apps.nexuslauncher",
		"com.sec.android.app.launcher", "com.miui.home",
		"com.huawei.android.launcher", "com.oppo.launcher",
		"com.oneplus.launcher",
	}
	lower := strings.ToLower(pkg)
	for _, p := range patterns {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

func GetThirdPartyApps(serial string) []string {
	adb, err := sdk.GetAdbBin()
	if err != nil {
		return nil
	}
	result, err := exec.Run([]string{adb, "-s", serial, "shell", "pm", "list", "packages", "-3"}, exec.WithTimeout(15000))
	if err != nil || result.ReturnCode != 0 {
		return nil
	}

	var apps []string
	for _, line := range strings.Split(strings.TrimSpace(result.Stdout), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "package:") {
			apps = append(apps, line[len("package:"):])
		}
	}
	sort.Strings(apps)
	return apps
}

func GetLaunchIntent(serial, pkg string) string {
	adb, err := sdk.GetAdbBin()
	if err != nil {
		return ""
	}

	// Try resolve-activity first
	result, _ := exec.Run([]string{
		adb, "-s", serial, "shell", "cmd", "package", "resolve-activity",
		"--brief", "-c", "android.intent.category.LAUNCHER",
		"-a", "android.intent.action.MAIN", pkg,
	}, exec.WithTimeout(10000))
	if result.ReturnCode == 0 && strings.TrimSpace(result.Stdout) != "" {
		var lines []string
		for _, l := range strings.Split(strings.TrimSpace(result.Stdout), "\n") {
			l = strings.TrimSpace(l)
			if strings.Contains(l, "/") {
				lines = append(lines, l)
			}
		}
		if len(lines) > 0 {
			return lines[len(lines)-1]
		}
	}

	// Fallback: dumpsys package
	result2, _ := exec.Run([]string{adb, "-s", serial, "shell", "dumpsys", "package", pkg}, exec.WithTimeout(10000))
	if result2.ReturnCode == 0 {
		inMain := false
		escapedPkg := strings.ReplaceAll(pkg, ".", "\\.")
		compRe := regexp.MustCompile(fmt.Sprintf(`(%s/[\w.]+)`, escapedPkg))
		for _, line := range strings.Split(result2.Stdout, "\n") {
			if strings.Contains(line, "android.intent.action.MAIN") {
				inMain = true
				continue
			}
			if inMain {
				m := compRe.FindStringSubmatch(line)
				if m != nil {
					return m[1]
				}
				trimmed := strings.TrimSpace(line)
				if trimmed != "" && !strings.HasPrefix(trimmed, "Action:") && !strings.HasPrefix(trimmed, "Category:") {
					inMain = false
				}
			}
		}
	}

	return ""
}

func ResolvePackage(serial, pkg string, allowForeground bool) (string, error) {
	if pkg != "" {
		return pkg, nil
	}

	if allowForeground {
		fg := GetForegroundApp(serial)
		if fg != nil && !IsSystemLauncher(fg.Package) {
			color.New(color.Faint).Print("Auto-detected foreground app: ")
			color.New(color.Bold, color.FgCyan).Println(fg.Package)
			return fg.Package, nil
		}
	}

	apps := GetThirdPartyApps(serial)
	if len(apps) == 0 {
		return "", cliErrors.NewCliError("No third-party apps found on device.")
	}

	pageSize := 20
	appsDisplay := apps
	if len(apps) > pageSize {
		color.New(color.Faint).Printf("%d apps found. Showing first %d. Specify a package name directly for others.\n", len(apps), pageSize)
		appsDisplay = apps[:pageSize]
	}

	fg := GetForegroundApp(serial)
	fgPkg := ""
	if fg != nil {
		fgPkg = fg.Package
	}
	ui.PrintAppTable(appsDisplay, fgPkg)

	idx, err := prompt.PromptSelectOne("Select an app", len(appsDisplay))
	if err != nil {
		return "", err
	}
	return appsDisplay[idx-1], nil
}

func AppKill(serial, pkg string) error {
	adb, err := sdk.GetAdbBin()
	if err != nil {
		return err
	}
	result, err := exec.Run([]string{adb, "-s", serial, "shell", "am", "force-stop", pkg}, exec.WithTimeout(10000))
	if err != nil {
		return err
	}
	if result.ReturnCode == 0 {
		fmt.Printf("%s %s\n", color.New(color.Bold, color.FgRed).Sprint("Killed:"), pkg)
		return nil
	}
	return cliErrors.NewCliError("Failed to kill %s: %s", pkg, result.Stderr)
}

func AppStart(serial, pkg string) error {
	adb, err := sdk.GetAdbBin()
	if err != nil {
		return err
	}
	launchComponent := GetLaunchIntent(serial, pkg)

	var result exec.RunResult
	if launchComponent != "" {
		result, err = exec.Run([]string{adb, "-s", serial, "shell", "am", "start", "-n", launchComponent}, exec.WithTimeout(10000))
	} else {
		result, err = exec.Run([]string{
			adb, "-s", serial, "shell", "monkey",
			"-p", pkg, "-c", "android.intent.category.LAUNCHER", "1",
		}, exec.WithTimeout(10000))
	}
	if err != nil {
		return err
	}

	if result.ReturnCode == 0 {
		activityInfo := ""
		if launchComponent != "" {
			activityInfo = fmt.Sprintf(" (%s)", launchComponent)
		}
		fmt.Printf("%s %s%s\n", color.New(color.Bold, color.FgGreen).Sprint("Started:"), pkg, activityInfo)
		return nil
	}
	return cliErrors.NewCliError("Failed to start %s: %s", pkg, result.Stderr)
}

func AppClear(serial, pkg string) error {
	adb, err := sdk.GetAdbBin()
	if err != nil {
		return err
	}
	result, err := exec.Run([]string{adb, "-s", serial, "shell", "pm", "clear", pkg}, exec.WithTimeout(15000))
	if err != nil {
		return err
	}
	if result.ReturnCode == 0 && strings.Contains(result.Stdout, "Success") {
		fmt.Printf("%s %s\n", color.New(color.Bold, color.FgYellow).Sprint("Cleared data:"), pkg)
		return nil
	}
	return cliErrors.NewCliError("Failed to clear data: %s", strings.TrimSpace(result.Stdout+result.Stderr))
}

func AppUninstall(serial, pkg string) error {
	adb, err := sdk.GetAdbBin()
	if err != nil {
		return err
	}
	result, err := exec.Run([]string{adb, "-s", serial, "uninstall", pkg}, exec.WithTimeout(30000))
	if err != nil {
		return err
	}
	if result.ReturnCode == 0 && strings.Contains(result.Stdout, "Success") {
		fmt.Printf("%s %s\n", color.New(color.Bold, color.FgRed).Sprint("Uninstalled:"), pkg)
		return nil
	}
	return cliErrors.NewCliError("Failed to uninstall: %s", strings.TrimSpace(result.Stdout+result.Stderr))
}

// extractAdbError extracts a clean error message from adb shell output
// that may contain Java stack traces. Returns just the meaningful first line.
func extractAdbError(output string) string {
	output = strings.TrimSpace(output)
	if output == "" {
		return "unknown error"
	}

	// Look for "Exception occurred while executing" pattern
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		// Extract the SecurityException / IllegalArgumentException message
		if idx := strings.Index(line, "Exception:"); idx != -1 {
			// Find the exception class name
			prefix := line[:idx+len("Exception")]
			// Get just the class name (last part after the last dot)
			if dotIdx := strings.LastIndex(prefix, "."); dotIdx != -1 {
				prefix = prefix[dotIdx+1:]
			}
			msg := strings.TrimSpace(line[idx+len("Exception:"):])
			if msg != "" {
				return prefix + ": " + msg
			}
			return prefix
		}
	}

	// Fallback: return just the first non-empty line
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "at ") && !strings.HasPrefix(line, "at\t") {
			return line
		}
	}
	return output
}
