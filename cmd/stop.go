package cmd

import (
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
	cliErrors "github.com/stringdong/emu/internal/errors"
)

func newStopCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stop [name]",
		Short: "Stop running emulator(s). Supports multi-select.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			running, err := device.GetRunningEmulators()
			if err != nil {
				return err
			}
			if len(running) == 0 {
				color.Yellow("No running emulators found.")
				return nil
			}

			all, _ := cmd.Flags().GetBool("all")
			var serials []string

			if all {
				for _, e := range running {
					serials = append(serials, e.Serial)
				}
			} else if len(args) > 0 {
				name := args[0]
				for _, e := range running {
					if e.AvdName == name || e.Serial == name {
						serials = []string{e.Serial}
						break
					}
				}
				if serials == nil {
					return cliErrors.NewCliError("No running emulator matching '%s'.", name)
				}
			} else {
				serials, err = device.ResolveSerials("")
				if err != nil {
					return err
				}
			}

			err = device.ForEachDevice(serials, func(serial string) error {
				return device.StopEmulator(serial)
			})
			if err != nil {
				return err
			}

			if all || len(serials) > 1 {
				color.New(color.Bold, color.FgGreen).Printf("[ok] %d emulator(s) stopped.\n", len(serials))
			}
			return nil
		},
	}
	cmd.Flags().BoolP("all", "a", false, "Stop all running emulators")
	return cmd
}
