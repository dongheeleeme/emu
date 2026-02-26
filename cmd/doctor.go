package cmd

import (
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/exec"
	"github.com/stringdong/emu/internal/sdk"
)

type checkResult struct {
	name       string
	status     string // "pass", "fail", "warn"
	detail     string
	suggestion string
}

const labelWidth = 34

func checkAndroidHome() checkResult {
	home, err := sdk.GetAndroidHome()
	if err != nil {
		return checkResult{"ANDROID_HOME", "fail", "not found", "Set ANDROID_HOME env var or install Android SDK via Android Studio"}
	}
	return checkResult{"ANDROID_HOME", "pass", home, ""}
}

func checkAdb() checkResult {
	adbPath, err := sdk.GetAdbBin()
	if err != nil {
		return checkResult{"Platform tools (adb)", "fail", "not found", "Install platform-tools: sdkmanager \"platform-tools\""}
	}
	result, _ := exec.Run([]string{adbPath, "--version"}, exec.WithTimeout(5000))
	re := regexp.MustCompile(`(\d+\.\d+\.\d+)`)
	m := re.FindString(result.Stdout)
	if m != "" {
		return checkResult{"Platform tools (adb)", "pass", "v" + m, ""}
	}
	return checkResult{"Platform tools (adb)", "pass", "found", ""}
}

func checkEmulator() checkResult {
	emPath, err := sdk.GetEmulatorBin()
	if err != nil {
		return checkResult{"Emulator", "fail", "not found", "Install emulator: sdkmanager \"emulator\""}
	}
	result, _ := exec.Run([]string{emPath, "-version"}, exec.WithTimeout(5000))
	re := regexp.MustCompile(`(\d+\.\d+\.\d+)`)
	m := re.FindString(result.Stdout)
	if m != "" {
		return checkResult{"Emulator", "pass", "v" + m, ""}
	}
	return checkResult{"Emulator", "pass", "found", ""}
}

func checkAvdManager() checkResult {
	_, err := sdk.GetAvdManagerBin()
	if err != nil {
		return checkResult{"Command-line tools (avdmanager)", "fail", "not found", "Install cmdline-tools: sdkmanager \"cmdline-tools;latest\""}
	}
	return checkResult{"Command-line tools (avdmanager)", "pass", "found", ""}
}

func checkSdkManager() checkResult {
	_, err := sdk.GetSdkManagerBin()
	if err != nil {
		return checkResult{"Command-line tools (sdkmanager)", "fail", "not found", "Install cmdline-tools: sdkmanager \"cmdline-tools;latest\""}
	}
	return checkResult{"Command-line tools (sdkmanager)", "pass", "found", ""}
}

func checkJava() checkResult {
	result, err := exec.Run([]string{"java", "-version"}, exec.WithTimeout(5000))
	if err != nil {
		return checkResult{"Java", "fail", "not found", "Install JDK 17+: https://adoptium.net or via Android Studio"}
	}
	output := result.Stderr
	if output == "" {
		output = result.Stdout
	}
	re := regexp.MustCompile(`(?:openjdk|java) version "([^"]+)"`)
	m := re.FindStringSubmatch(output)
	if m != nil {
		runtimeRe := regexp.MustCompile(`(?i)(OpenJDK|Java\(TM\))`)
		rm := runtimeRe.FindString(output)
		rt := "java"
		if rm != "" {
			rt = strings.ToLower(strings.ReplaceAll(rm, "(TM)", ""))
		}
		return checkResult{"Java", "pass", fmt.Sprintf("%s %s", rt, m[1]), ""}
	}
	if result.ReturnCode == 0 {
		return checkResult{"Java", "pass", "found", ""}
	}
	return checkResult{"Java", "fail", "not found", "Install JDK 17+: https://adoptium.net or via Android Studio"}
}

func checkHwAccel() checkResult {
	switch runtime.GOOS {
	case "darwin":
		result, _ := exec.Run([]string{"sysctl", "kern.hv_support"}, exec.WithTimeout(5000))
		if strings.Contains(result.Stdout, "1") {
			return checkResult{"Hardware acceleration", "pass", "Hypervisor.framework", ""}
		}
		return checkResult{"Hardware acceleration", "warn", "not supported", "Hypervisor.framework not available on this Mac"}
	case "linux":
		if _, err := os.Stat("/dev/kvm"); err == nil {
			return checkResult{"Hardware acceleration", "pass", "KVM", ""}
		}
		return checkResult{"Hardware acceleration", "warn", "/dev/kvm not found", "Enable KVM: sudo apt install qemu-kvm && sudo adduser $USER kvm"}
	default:
		return checkResult{"Hardware acceleration", "warn", "unknown platform", "Could not determine hardware acceleration support"}
	}
}

func checkAvds() checkResult {
	emPath, err := sdk.GetEmulatorBin()
	if err != nil {
		return checkResult{"Available AVDs", "warn", "could not list", "Fix emulator issues above, then run \"emu list\""}
	}
	result, _ := exec.Run([]string{emPath, "-list-avds"}, exec.WithTimeout(10000))
	if result.ReturnCode != 0 {
		return checkResult{"Available AVDs", "warn", "could not list", "Run \"emu list\" after fixing emulator issues above"}
	}
	var avds []string
	for _, l := range strings.Split(strings.TrimSpace(result.Stdout), "\n") {
		if strings.TrimSpace(l) != "" {
			avds = append(avds, l)
		}
	}
	if len(avds) == 0 {
		return checkResult{"Available AVDs", "warn", "none found", "Create an AVD: emu create"}
	}
	return checkResult{"Available AVDs", "pass", fmt.Sprintf("%d AVD(s) found", len(avds)), ""}
}

func checkAdbConnectivity() checkResult {
	adbPath, err := sdk.GetAdbBin()
	if err != nil {
		return checkResult{"ADB connectivity", "warn", "not reachable", "Fix adb issues above, then run \"adb devices\""}
	}
	result, _ := exec.Run([]string{adbPath, "devices"}, exec.WithTimeout(5000))
	if result.ReturnCode != 0 {
		return checkResult{"ADB connectivity", "warn", "adb server not responding", "Run \"adb start-server\" to start the ADB daemon"}
	}
	lines := strings.Split(strings.TrimSpace(result.Stdout), "\n")
	var devices []string
	if len(lines) > 1 {
		for _, l := range lines[1:] {
			if strings.TrimSpace(l) != "" {
				devices = append(devices, l)
			}
		}
	}
	if len(devices) == 0 {
		return checkResult{"ADB connectivity", "pass", "server running, no devices", ""}
	}
	return checkResult{"ADB connectivity", "pass", fmt.Sprintf("%d device(s) connected", len(devices)), ""}
}

func printResults(results []checkResult) {
	failCount, warnCount := 0, 0
	dim := color.New(color.Faint)

	for _, r := range results {
		icon := color.GreenString("[ok]")
		if r.status == "fail" {
			icon = color.RedString("[FAIL]")
		} else if r.status == "warn" {
			icon = color.YellowString("[!]")
		}

		dotsLen := labelWidth - len(r.name)
		if dotsLen < 1 {
			dotsLen = 1
		}
		dots := strings.Repeat("·", dotsLen)

		detail := color.GreenString(r.detail)
		if r.status == "fail" {
			detail = color.RedString(r.detail)
		} else if r.status == "warn" {
			detail = color.YellowString(r.detail)
		}

		fmt.Printf("  %s %s %s %s\n", r.name, dim.Sprint(dots), icon, detail)

		if r.suggestion != "" && r.status != "pass" {
			dim.Printf("    → %s\n", r.suggestion)
		}

		if r.status == "fail" {
			failCount++
		}
		if r.status == "warn" {
			warnCount++
		}
	}

	fmt.Println()
	if failCount == 0 && warnCount == 0 {
		color.New(color.Bold, color.FgGreen).Println("  [ok] All checks passed. Your environment is ready!")
	} else {
		var parts []string
		if failCount > 0 {
			parts = append(parts, fmt.Sprintf("%d issue(s)", failCount))
		}
		if warnCount > 0 {
			parts = append(parts, fmt.Sprintf("%d warning(s)", warnCount))
		}
		color.New(color.Bold, color.FgRed).Printf("  [FAIL] %s found. Fix the items above to use emu.\n", strings.Join(parts, ", "))
	}
	fmt.Println()
}

func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check system prerequisites and environment setup",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println()
			color.New(color.Bold, color.FgCyan).Print("emu doctor")
			color.New(color.Faint).Println(" — binary mode")
			color.New(color.Faint).Println("  Checking your environment...")
			fmt.Println()

			results := []checkResult{
				checkAndroidHome(),
				checkAdb(),
				checkEmulator(),
				checkAvdManager(),
				checkSdkManager(),
				checkJava(),
				checkHwAccel(),
				checkAvds(),
				checkAdbConnectivity(),
			}

			printResults(results)
			return nil
		},
	}
}
