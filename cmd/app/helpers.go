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

var focusComponentRe = regexp.MustCompile(`([\w.]+)/([\w.$]+)`)

// parseForegroundApp extracts the focused package/activity from `dumpsys window`
// output. mCurrentFocus is preferred; mFocusedApp is the fallback (e.g. while the
// focused window is a system overlay without a component name).
func parseForegroundApp(dump string) *types.ForegroundApp {
	lines := strings.Split(dump, "\n")
	for _, key := range []string{"mCurrentFocus", "mFocusedApp"} {
		for _, line := range lines {
			if !strings.Contains(line, key) {
				continue
			}
			if m := focusComponentRe.FindStringSubmatch(line); m != nil {
				return &types.ForegroundApp{Package: m[1], Activity: m[2]}
			}
		}
	}
	return nil
}

func GetForegroundApp(serial string) *types.ForegroundApp {
	adb, err := sdk.GetAdbBin()
	if err != nil {
		return nil
	}
	// `dumpsys window displays` lacks these fields on older Android (e.g. API 28),
	// so query the full dump but filter on-device to keep the transfer small.
	result, err := exec.Run([]string{adb, "-s", serial, "shell",
		"dumpsys window | grep -E 'mCurrentFocus|mFocusedApp'"}, exec.WithTimeout(10000))
	if err != nil || result.ReturnCode != 0 {
		return nil
	}
	return parseForegroundApp(result.Stdout)
}

// PackageInstalled reports whether pkg is installed on the device.
func PackageInstalled(serial, pkg string) bool {
	adb, err := sdk.GetAdbBin()
	if err != nil {
		return false
	}
	result, err := exec.Run([]string{adb, "-s", serial, "shell", "pm", "path", pkg}, exec.WithTimeout(10000))
	return err == nil && result.ReturnCode == 0 && strings.Contains(result.Stdout, "package:")
}

// cleanMonkeyError reduces monkey's noisy output to its meaningful line.
func cleanMonkeyError(output string) string {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "No activities found") || strings.HasPrefix(line, "** ") || strings.HasPrefix(line, "Error") {
			return strings.TrimPrefix(line, "** ")
		}
	}
	return "no launchable activity found"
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

const tablePageSize = 20

func ResolvePackage(serial, pkg string, allowForeground bool) (string, error) {
	if pkg != "" {
		return pkg, nil
	}

	fg := GetForegroundApp(serial)
	if allowForeground && fg != nil && !IsSystemLauncher(fg.Package) {
		color.New(color.Faint).Print("Auto-detected foreground app: ")
		color.New(color.Bold, color.FgCyan).Println(fg.Package)
		return fg.Package, nil
	}

	apps := GetThirdPartyApps(serial)
	if len(apps) == 0 {
		return "", cliErrors.NewCliError("No third-party apps found on device. Pass a package name explicitly.")
	}
	fgPkg := ""
	if fg != nil {
		fgPkg = fg.Package
	}

	if err := prompt.RequireTTY("Select an app"); err != nil {
		return "", err
	}
	if len(apps) <= tablePageSize {
		ui.PrintAppTable(apps, fgPkg)
		idx, err := prompt.PromptSelectOne("Select an app", len(apps))
		if err != nil {
			return "", err
		}
		return apps[idx-1], nil
	}

	// Long list: a numbered table would hide most apps, so offer a filterable list.
	options := make([]string, len(apps))
	byOption := make(map[string]string, len(apps))
	for i, a := range apps {
		label := a
		if a == fgPkg {
			label += "  (foreground)"
		}
		options[i] = label
		byOption[label] = a
	}
	chosen, err := prompt.PromptSelectFiltered(fmt.Sprintf("Select an app (%d installed)", len(apps)), options, 15)
	if err != nil {
		return "", err
	}
	return byOption[chosen], nil
}

// ResolvePackages resolves the target package for every serial. With an explicit
// package, or when picking from a list, one answer applies to all devices. When
// auto-detecting the foreground app each device is asked separately, since
// different devices often show different apps.
func ResolvePackages(serials []string, pkg string, allowForeground bool) (map[string]string, error) {
	out := make(map[string]string, len(serials))
	if pkg != "" || !allowForeground || len(serials) == 1 {
		resolved, err := ResolvePackage(serials[0], pkg, allowForeground)
		if err != nil {
			return nil, err
		}
		for _, s := range serials {
			out[s] = resolved
		}
		return out, nil
	}
	for _, s := range serials {
		color.New(color.Faint).Printf("[%s] ", s)
		resolved, err := ResolvePackage(s, "", true)
		if err != nil {
			return nil, err
		}
		out[s] = resolved
	}
	return out, nil
}

// DescribeTargets renders what an action will touch, e.g. for confirmations.
func DescribeTargets(serials []string, pkgs map[string]string, prep string) string {
	unique := map[string]bool{}
	for _, p := range pkgs {
		unique[p] = true
	}
	if len(unique) == 1 {
		p := pkgs[serials[0]]
		if len(serials) == 1 {
			return fmt.Sprintf("'%s'", p)
		}
		return fmt.Sprintf("'%s' %s %d device(s)", p, prep, len(serials))
	}
	parts := make([]string, len(serials))
	for i, s := range serials {
		parts[i] = fmt.Sprintf("'%s' (%s)", pkgs[s], s)
	}
	return strings.Join(parts, ", ")
}

func AppKill(serial, pkg string) error {
	adb, err := sdk.GetAdbBin()
	if err != nil {
		return err
	}
	if !PackageInstalled(serial, pkg) {
		return cliErrors.NewCliError("Package '%s' is not installed on %s.", pkg, serial)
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
	if !PackageInstalled(serial, pkg) {
		return cliErrors.NewCliError("Package '%s' is not installed on %s.", pkg, serial)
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
	return cliErrors.NewCliError("Failed to start %s: %s", pkg, cleanMonkeyError(result.Stdout+"\n"+result.Stderr))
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
