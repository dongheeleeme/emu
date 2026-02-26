package toggle

import (
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
	cliErrors "github.com/stringdong/emu/internal/errors"
	"github.com/stringdong/emu/internal/exec"
	"github.com/stringdong/emu/internal/sdk"
)

func newLayoutBoundsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "layout-bounds",
		Short: "Toggle layout boundary visualization on device(s).",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			serial, _ := cmd.Flags().GetString("serial")
			serials, err := device.ResolveSerials(serial)
			if err != nil {
				return err
			}

			return device.ForEachDevice(serials, func(s string) error {
				adb, err := sdk.GetAdbBin()
				if err != nil {
					return err
				}

				current, err := exec.Run([]string{adb, "-s", s, "shell", "getprop", "debug.layout"})
				if err != nil {
					return err
				}
				isOn := strings.TrimSpace(current.Stdout) == "true"
				newValue := "true"
				if isOn {
					newValue = "false"
				}

				setResult, err := exec.Run([]string{adb, "-s", s, "shell", "setprop", "debug.layout", newValue})
				if err != nil {
					return err
				}
				if setResult.ReturnCode != 0 {
					return cliErrors.NewCliError("Failed to set debug.layout: %s", setResult.Stderr)
				}

				exec.Run([]string{adb, "-s", s, "shell", "service", "call", "activity", "1599295570"})

				if newValue == "true" {
					color.New(color.Bold, color.FgGreen).Println("Layout bounds: ON")
				} else {
					color.New(color.Bold, color.FgYellow).Println("Layout bounds: OFF")
				}
				return nil
			})
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	return cmd
}
