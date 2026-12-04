package cmd

import (
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
)

func newStopCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "stop [name-or-serial...]",
		Short:             "Stop running emulator(s) and wait for shutdown. Supports multi-select.",
		ValidArgsFunction: completeRunningEmulators,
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
			selected, err := device.ResolveRunning(args, all, "Stop which emulator(s)?")
			if err != nil {
				return err
			}
			serials := make([]string, len(selected))
			for i, e := range selected {
				serials[i] = e.Serial
			}
			return device.ForEachDevice(serials, device.StopEmulator)
		},
	}
	cmd.Flags().BoolP("all", "a", false, "Stop all running emulators")
	return cmd
}
