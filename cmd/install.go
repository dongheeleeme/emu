package cmd

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
	cliErrors "github.com/stringdong/emu/internal/errors"
	"github.com/stringdong/emu/internal/exec"
	"github.com/stringdong/emu/internal/sdk"
)

func newInstallCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "install <apk>",
		Short: "Install an APK on emulator(s). Supports multi-select.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			apkPath, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			info, err := os.Stat(apkPath)
			if err != nil {
				return cliErrors.NewCliError("APK not found: %s", args[0])
			}
			if strings.ToLower(filepath.Ext(apkPath)) != ".apk" {
				color.New(color.Bold, color.FgYellow).Printf("Warning: File does not have .apk extension: %s\n", args[0])
			}

			serial, _ := cmd.Flags().GetString("serial")
			replace, _ := cmd.Flags().GetBool("replace")

			serials, err := device.ResolveSerials(serial)
			if err != nil {
				return err
			}

			apkName := filepath.Base(apkPath)
			sizeMb := float64(info.Size()) / (1024 * 1024)

			return device.ForEachDevice(serials, func(s string) error {
				adb, err := sdk.GetAdbBin()
				if err != nil {
					return err
				}
				installCmd := []string{adb, "-s", s, "install"}
				if replace {
					installCmd = append(installCmd, "-r")
				}
				installCmd = append(installCmd, apkPath)

				color.New(color.Bold, color.FgCyan).Printf("Installing %s (%.1f MB)...\n", apkName, sizeMb)

				result, err := exec.Run(installCmd, exec.WithTimeout(120000))
				if err != nil {
					return err
				}
				if result.ReturnCode == 0 && strings.Contains(result.Stdout, "Success") {
					color.New(color.Bold, color.FgGreen).Printf("[ok] Successfully installed %s\n", apkName)
					return nil
				}
				errMsg := strings.TrimSpace(result.Stdout + result.Stderr)
				return cliErrors.NewCliError("Installation failed: %s", errMsg)
			})
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	cmd.Flags().Bool("replace", true, "Replace existing app")
	return cmd
}
