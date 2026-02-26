package cmd

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
	cliErrors "github.com/stringdong/emu/internal/errors"
	"github.com/stringdong/emu/internal/exec"
	"github.com/stringdong/emu/internal/sdk"
)

func newScreenshotCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "screenshot",
		Short: "Capture screenshot(s). Supports multi-select.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			output, _ := cmd.Flags().GetString("output")
			serial, _ := cmd.Flags().GetString("serial")

			serials, err := device.ResolveSerials(serial)
			if err != nil {
				return err
			}

			return device.ForEachDevice(serials, func(s string) error {
				var outPath string
				if output != "" && len(serials) == 1 {
					outPath = output
				} else {
					ts := time.Now().Format("20060102T150405")
					suffix := ""
					if len(serials) > 1 {
						suffix = "_" + strings.ReplaceAll(s, "-", "_")
					}
					outPath = fmt.Sprintf("screenshot_%s%s.png", ts, suffix)
				}

				adb, err := sdk.GetAdbBin()
				if err != nil {
					return err
				}
				devicePath := "/sdcard/emu_screenshot.png"
				color.New(color.Bold, color.FgCyan).Println("Capturing screenshot...")

				capResult, err := exec.Run([]string{adb, "-s", s, "shell", "screencap", "-p", devicePath}, exec.WithTimeout(15000))
				if err != nil {
					return err
				}
				if capResult.ReturnCode != 0 {
					return cliErrors.NewCliError("screencap failed: %s", capResult.Stderr)
				}

				pullResult, err := exec.Run([]string{adb, "-s", s, "pull", devicePath, outPath}, exec.WithTimeout(15000))
				if err != nil {
					return err
				}
				if pullResult.ReturnCode != 0 {
					return cliErrors.NewCliError("pull failed: %s", pullResult.Stderr)
				}

				exec.Run([]string{adb, "-s", s, "shell", "rm", devicePath}, exec.WithTimeout(5000))

				absPath, _ := filepath.Abs(outPath)
				fmt.Printf("%s %s\n", color.New(color.Bold, color.FgGreen).Sprint("[ok] Screenshot saved:"), absPath)
				return nil
			})
		},
	}
	cmd.Flags().StringP("output", "o", "", "Output file path (auto-suffixed for multi)")
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	return cmd
}
