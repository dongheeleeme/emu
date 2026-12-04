package app

import (
	"fmt"
	"math"
	"os"
	"regexp"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
	cliErrors "github.com/stringdong/emu/internal/errors"
	"github.com/stringdong/emu/internal/exec"
	"github.com/stringdong/emu/internal/prompt"
	"github.com/stringdong/emu/internal/sdk"
	"github.com/stringdong/emu/internal/ui"
	"golang.org/x/term"
)

func NewAppCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "app",
		Short: "App management commands (adb-idea style). All support multi-device.",
	}
	cmd.AddCommand(
		newCurrentCmd(),
		newInfoCmd(),
		newListCmd(),
		newKillCmd(),
		newStartCmd(),
		newRestartCmd(),
		newClearCmd(),
		newClearRestartCmd(),
		newUninstallCmd(),
		newDeepLinkCmd(),
		newGrantCmd(),
		newRevokeCmd(),
	)
	for _, sub := range cmd.Commands() {
		switch sub.Name() {
		case "kill", "start", "restart", "clear", "clear-restart", "uninstall", "info":
			sub.ValidArgsFunction = CompletePackages
		case "grant", "revoke":
			sub.ValidArgsFunction = completePermissionThenPackage
		}
		switch sub.Name() {
		case "clear", "clear-restart", "uninstall":
			sub.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
		}
	}
	return cmd
}

func newCurrentCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "current",
		Short: "Show current foreground app on each device.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			serial, _ := cmd.Flags().GetString("serial")
			serials, err := device.ResolveSerials(serial)
			if err != nil {
				return err
			}
			return device.ForEachDevice(serials, func(s string) error {
				fg := GetForegroundApp(s)
				if fg == nil {
					color.Yellow("Could not detect foreground app.")
					return nil
				}
				width := 80
				if w, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 {
					width = w
				}
				border := strings.Repeat("─", width-2)
				cyan := color.New(color.FgCyan)
				bold := color.New(color.Bold)
				cyan.Println("┌" + border + "┐")
				fmt.Printf("%s%s\n", cyan.Sprint("│"), bold.Sprint("  Foreground App"))
				cyan.Println("│")
				fmt.Printf("%s  %s  %s\n", cyan.Sprint("│"), bold.Sprint("Package:"), fg.Package)
				fmt.Printf("%s  %s %s\n", cyan.Sprint("│"), bold.Sprint("Activity:"), fg.Activity)
				cyan.Println("└" + border + "┘")
				return nil
			})
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	return cmd
}

func newInfoCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "info [package]",
		Short: "Show detailed app information (version, SDK, permissions, paths).",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			serial, _ := cmd.Flags().GetString("serial")
			serials, err := device.ResolveSerials(serial)
			if err != nil {
				return err
			}
			pkg := ""
			if len(args) > 0 {
				pkg = args[0]
			}
			pkgs, err := ResolvePackages(serials, pkg, true)
			if err != nil {
				return err
			}
			return device.ForEachDevice(serials, func(s string) error {
				adb, err := sdk.GetAdbBin()
				if err != nil {
					return err
				}
				result, err := exec.Run([]string{adb, "-s", s, "shell", "dumpsys", "package", pkgs[s]}, exec.WithTimeout(15000))
				if err != nil {
					return err
				}
				if result.ReturnCode != 0 {
					return cliErrors.NewCliError("Failed to get info for %s: %s", pkgs[s], result.Stderr)
				}
				if !strings.Contains(result.Stdout, "versionName=") {
					return cliErrors.NewCliError("Package '%s' not found on device.", pkgs[s])
				}
				printAppInfoBox(pkgs[s], result.Stdout)
				return nil
			})
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	return cmd
}

func printAppInfoBox(pkg, output string) {
	versionName, versionCode, minSdk, targetSdk := "—", "—", "—", "—"
	codePath, dataDir, firstInstall, lastUpdate := "—", "—", "—", "—"
	debuggable := false

	type permEntry struct {
		name    string
		granted bool
	}
	var perms []permEntry

	grantedRe := regexp.MustCompile(`^\s*(android\.permission\.\S+):\s+granted=(true|false)`)
	vcRe := regexp.MustCompile(`versionCode=(\d+)`)
	minRe := regexp.MustCompile(`minSdk=(\d+)`)
	targetRe := regexp.MustCompile(`targetSdk=(\d+)`)

	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "versionName=") {
			versionName = strings.SplitN(trimmed, "=", 2)[1]
		} else if strings.HasPrefix(trimmed, "versionCode=") {
			if m := vcRe.FindStringSubmatch(trimmed); m != nil {
				versionCode = m[1]
			}
			if m := minRe.FindStringSubmatch(trimmed); m != nil {
				minSdk = m[1]
			}
			if m := targetRe.FindStringSubmatch(trimmed); m != nil {
				targetSdk = m[1]
			}
		} else if strings.HasPrefix(trimmed, "codePath=") {
			codePath = strings.SplitN(trimmed, "=", 2)[1]
		} else if strings.HasPrefix(trimmed, "dataDir=") {
			dataDir = strings.SplitN(trimmed, "=", 2)[1]
		} else if strings.HasPrefix(trimmed, "firstInstallTime=") {
			firstInstall = strings.SplitN(trimmed, "=", 2)[1]
		} else if strings.HasPrefix(trimmed, "lastUpdateTime=") {
			lastUpdate = strings.SplitN(trimmed, "=", 2)[1]
		} else if strings.Contains(trimmed, "DEBUGGABLE") {
			debuggable = true
		}

		if m := grantedRe.FindStringSubmatch(line); m != nil {
			perms = append(perms, permEntry{m[1], m[2] == "true"})
		}
	}

	// Fallback: requested permissions block
	if len(perms) == 0 {
		inRequested := false
		for _, line := range strings.Split(output, "\n") {
			if strings.Contains(line, "requested permissions:") {
				inRequested = true
				continue
			}
			if inRequested {
				trimmed := strings.TrimSpace(line)
				if strings.HasPrefix(trimmed, "android.permission.") {
					perms = append(perms, permEntry{trimmed, true})
				} else if trimmed != "" && !strings.HasPrefix(trimmed, "android.") {
					inRequested = false
				}
			}
		}
	}

	width := 80
	if w, _, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 {
		width = int(math.Min(float64(w), 80))
	}
	border := strings.Repeat("─", width-2)
	cyan := color.New(color.FgCyan)
	bold := color.New(color.Bold)
	dim := color.New(color.Faint)

	row := func(label, value string) {
		fmt.Printf("%s  %-12s %s\n", cyan.Sprint("│"), bold.Sprint(label), value)
	}

	cyan.Println("┌" + border + "┐")
	fmt.Printf("%s  %s %s\n", cyan.Sprint("│"), bold.Sprint("App Info:"), color.CyanString(pkg))
	cyan.Println("│")
	row("Version:", fmt.Sprintf("%s %s", versionName, dim.Sprintf("(code: %s)", versionCode)))
	row("SDK:", fmt.Sprintf("min %s / target %s", minSdk, targetSdk))
	debugStr := dim.Sprint("No")
	if debuggable {
		debugStr = color.GreenString("Yes")
	}
	row("Debuggable:", debugStr)
	row("Install:", firstInstall)
	row("Updated:", lastUpdate)
	row("APK:", codePath)
	row("Data:", dataDir)

	if len(perms) > 0 {
		cyan.Println("│")
		fmt.Printf("%s  %s\n", cyan.Sprint("│"), bold.Sprintf("Permissions (%d):", len(perms)))
		for _, p := range perms {
			name := strings.TrimPrefix(p.name, "android.permission.")
			if p.granted {
				fmt.Printf("%s    %s %s\n", cyan.Sprint("│"), color.GreenString("+"), name)
			} else {
				fmt.Printf("%s    %s %s\n", cyan.Sprint("│"), color.RedString("-"), dim.Sprint(name))
			}
		}
	}
	cyan.Println("└" + border + "┘")
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List installed 3rd-party apps. Single device only.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			serial, _ := cmd.Flags().GetString("serial")
			filterFlag, _ := cmd.Flags().GetString("filter")

			s, err := device.ResolveSerialSingle(serial)
			if err != nil {
				return err
			}
			apps := GetThirdPartyApps(s)
			if len(apps) == 0 {
				color.Yellow("No 3rd-party apps installed.")
				return nil
			}

			if filterFlag != "" {
				kw := strings.ToLower(filterFlag)
				var filtered []string
				for _, a := range apps {
					if strings.Contains(strings.ToLower(a), kw) {
						filtered = append(filtered, a)
					}
				}
				if len(filtered) == 0 {
					color.Yellow("No apps matching '%s'.", filterFlag)
					return nil
				}
				apps = filtered
			}

			fg := GetForegroundApp(s)
			fgPkg := ""
			if fg != nil {
				fgPkg = fg.Package
			}

			color.New(color.Bold, color.FgCyan).Println("Installed Apps (3rd-party)")
			ui.PrintAppTable(apps, fgPkg)
			color.New(color.Faint).Printf("Total: %d app(s)  |  * = foreground\n", len(apps))
			return nil
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	cmd.Flags().StringP("filter", "f", "", "Filter by keyword")
	return cmd
}

func newKillCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "kill [package]",
		Short: "Kill (force-stop) an app on device(s). Default: foreground app.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			serial, _ := cmd.Flags().GetString("serial")
			serials, err := device.ResolveSerials(serial)
			if err != nil {
				return err
			}
			pkg := ""
			if len(args) > 0 {
				pkg = args[0]
			}
			pkgs, err := ResolvePackages(serials, pkg, true)
			if err != nil {
				return err
			}
			return device.ForEachDevice(serials, func(s string) error {
				return AppKill(s, pkgs[s])
			})
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	return cmd
}

func newStartCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "start [package]",
		Short: "Launch an app on device(s).",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			serial, _ := cmd.Flags().GetString("serial")
			serials, err := device.ResolveSerials(serial)
			if err != nil {
				return err
			}
			pkg := ""
			if len(args) > 0 {
				pkg = args[0]
			}
			pkgs, err := ResolvePackages(serials, pkg, false)
			if err != nil {
				return err
			}
			return device.ForEachDevice(serials, func(s string) error {
				return AppStart(s, pkgs[s])
			})
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	return cmd
}

func newRestartCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "restart [package]",
		Short: "Restart an app on device(s) (kill -> start).",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			serial, _ := cmd.Flags().GetString("serial")
			serials, err := device.ResolveSerials(serial)
			if err != nil {
				return err
			}
			pkg := ""
			if len(args) > 0 {
				pkg = args[0]
			}
			pkgs, err := ResolvePackages(serials, pkg, true)
			if err != nil {
				return err
			}
			return device.ForEachDevice(serials, func(s string) error {
				if err := AppKill(s, pkgs[s]); err != nil {
					return err
				}
				return AppStart(s, pkgs[s])
			})
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	return cmd
}

func newClearCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clear [package]",
		Short: "Clear app data on device(s).",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			serial, _ := cmd.Flags().GetString("serial")
			serials, err := device.ResolveSerials(serial)
			if err != nil {
				return err
			}
			pkg := ""
			if len(args) > 0 {
				pkg = args[0]
			}
			pkgs, err := ResolvePackages(serials, pkg, true)
			if err != nil {
				return err
			}

			targetDesc := DescribeTargets(serials, pkgs, "on")
			color.New(color.Bold, color.FgYellow).Printf("[!] This will clear all data for %s!\n", targetDesc)

			if yes, _ := cmd.Flags().GetBool("yes"); !yes {
				confirmed, err := prompt.PromptConfirm("Are you sure?")
				if err != nil {
					return err
				}
				if !confirmed {
					color.New(color.Faint).Println("Cancelled.")
					return cliErrors.ErrUserCancelled
				}
			}

			return device.ForEachDevice(serials, func(s string) error {
				return AppClear(s, pkgs[s])
			})
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	return cmd
}

func newClearRestartCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clear-restart [package]",
		Short: "Clear app data and restart on device(s).",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			serial, _ := cmd.Flags().GetString("serial")
			serials, err := device.ResolveSerials(serial)
			if err != nil {
				return err
			}
			pkg := ""
			if len(args) > 0 {
				pkg = args[0]
			}
			pkgs, err := ResolvePackages(serials, pkg, true)
			if err != nil {
				return err
			}

			targetDesc := DescribeTargets(serials, pkgs, "on")
			color.New(color.Bold, color.FgYellow).Printf("[!] This will clear all data for %s and restart!\n", targetDesc)

			if yes, _ := cmd.Flags().GetBool("yes"); !yes {
				confirmed, err := prompt.PromptConfirm("Are you sure?")
				if err != nil {
					return err
				}
				if !confirmed {
					color.New(color.Faint).Println("Cancelled.")
					return cliErrors.ErrUserCancelled
				}
			}

			return device.ForEachDevice(serials, func(s string) error {
				if err := AppClear(s, pkgs[s]); err != nil {
					return err
				}
				return AppStart(s, pkgs[s])
			})
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	return cmd
}

func newUninstallCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "uninstall [package]",
		Short: "Uninstall an app from device(s).",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			serial, _ := cmd.Flags().GetString("serial")
			serials, err := device.ResolveSerials(serial)
			if err != nil {
				return err
			}
			pkg := ""
			if len(args) > 0 {
				pkg = args[0]
			}
			pkgs, err := ResolvePackages(serials, pkg, true)
			if err != nil {
				return err
			}

			targetDesc := DescribeTargets(serials, pkgs, "from")
			color.New(color.Bold, color.FgYellow).Printf("[!] This will uninstall %s!\n", targetDesc)

			if yes, _ := cmd.Flags().GetBool("yes"); !yes {
				confirmed, err := prompt.PromptConfirm("Are you sure?")
				if err != nil {
					return err
				}
				if !confirmed {
					color.New(color.Faint).Println("Cancelled.")
					return cliErrors.ErrUserCancelled
				}
			}

			return device.ForEachDevice(serials, func(s string) error {
				return AppUninstall(s, pkgs[s])
			})
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	return cmd
}

func newDeepLinkCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "deep-link <uri>",
		Short:   "Open a deep link URI on device(s)",
		Example: "  emu app deep-link https://example.com\n  emu app deep-link myapp://path/to/screen",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				return cliErrors.NewCliError("Missing required argument: <uri>\n\nUsage:\n  emu app deep-link <uri>")
			}
			if len(args) > 1 {
				return cliErrors.NewCliError("Too many arguments. Expected: emu app deep-link <uri>")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			serial, _ := cmd.Flags().GetString("serial")
			serials, err := device.ResolveSerials(serial)
			if err != nil {
				return err
			}
			uri := args[0]
			return device.ForEachDevice(serials, func(s string) error {
				adb, err := sdk.GetAdbBin()
				if err != nil {
					return err
				}
				result, err := exec.Run([]string{adb, "-s", s, "shell", "am", "start", "-a", "android.intent.action.VIEW", "-d", uri}, exec.WithTimeout(10000))
				if err != nil {
					return err
				}
				if result.ReturnCode != 0 {
					return cliErrors.NewCliError("Failed to open deep link: %s", result.Stderr)
				}
				fmt.Printf("%s %s\n", color.New(color.Bold, color.FgGreen).Sprint("Opened:"), uri)
				return nil
			})
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	return cmd
}

func newGrantCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "grant <permission> [package]",
		Short: "Grant a runtime permission to an app",
		Example: `  emu app grant camera
  emu app grant location com.example.myapp
  emu app grant android.permission.CAMERA`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				return cliErrors.NewCliError("Missing required argument: <permission>\n\nUsage:\n  emu app grant <permission> [package]\n\nShorthands: camera, location, microphone, storage, contacts, phone, sms, notifications, bluetooth")
			}
			if len(args) > 2 {
				return cliErrors.NewCliError("Too many arguments. Expected: emu app grant <permission> [package]")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			fullPermission := ExpandPermission(args[0])
			serial, _ := cmd.Flags().GetString("serial")
			serials, err := device.ResolveSerials(serial)
			if err != nil {
				return err
			}
			pkg := ""
			if len(args) > 1 {
				pkg = args[1]
			}
			pkgs, err := ResolvePackages(serials, pkg, true)
			if err != nil {
				return err
			}
			return device.ForEachDevice(serials, func(s string) error {
				adb, err := sdk.GetAdbBin()
				if err != nil {
					return err
				}
				result, err := exec.Run([]string{adb, "-s", s, "shell", "pm", "grant", pkgs[s], fullPermission}, exec.WithTimeout(10000))
				if err != nil {
					return err
				}
				if result.ReturnCode != 0 {
					return cliErrors.NewCliError("Failed to grant %s: %s", fullPermission, extractAdbError(result.Stdout+result.Stderr))
				}
				fmt.Printf("%s %s → %s\n", color.New(color.Bold, color.FgGreen).Sprint("Granted:"), fullPermission, pkgs[s])
				return nil
			})
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	return cmd
}

func newRevokeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "revoke <permission> [package]",
		Short: "Revoke a runtime permission from an app",
		Example: `  emu app revoke camera
  emu app revoke location com.example.myapp`,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) < 1 {
				return cliErrors.NewCliError("Missing required argument: <permission>\n\nUsage:\n  emu app revoke <permission> [package]\n\nShorthands: camera, location, microphone, storage, contacts, phone, sms, notifications, bluetooth")
			}
			if len(args) > 2 {
				return cliErrors.NewCliError("Too many arguments. Expected: emu app revoke <permission> [package]")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			fullPermission := ExpandPermission(args[0])
			serial, _ := cmd.Flags().GetString("serial")
			serials, err := device.ResolveSerials(serial)
			if err != nil {
				return err
			}
			pkg := ""
			if len(args) > 1 {
				pkg = args[1]
			}
			pkgs, err := ResolvePackages(serials, pkg, true)
			if err != nil {
				return err
			}
			return device.ForEachDevice(serials, func(s string) error {
				adb, err := sdk.GetAdbBin()
				if err != nil {
					return err
				}
				result, err := exec.Run([]string{adb, "-s", s, "shell", "pm", "revoke", pkgs[s], fullPermission}, exec.WithTimeout(10000))
				if err != nil {
					return err
				}
				if result.ReturnCode != 0 {
					return cliErrors.NewCliError("Failed to revoke %s: %s", fullPermission, extractAdbError(result.Stdout+result.Stderr))
				}
				fmt.Printf("%s %s → %s\n", color.New(color.Bold, color.FgYellow).Sprint("Revoked:"), fullPermission, pkgs[s])
				return nil
			})
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	return cmd
}
