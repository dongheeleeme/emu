package cmd

import (
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
)

func newRestartCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "restart [name-or-serial...]",
		Short:             "Restart running emulator(s) (stop -> start). Supports multi-select.",
		ValidArgsFunction: completeRunningEmulators,
		RunE: func(cmd *cobra.Command, args []string) error {
			selected, err := device.ResolveRunning(args, false, "Restart which emulator(s)?")
			if err != nil {
				return err
			}
			names := make([]string, 0, len(selected))
			for _, e := range selected {
				names = append(names, e.AvdName)
			}
			noWait, _ := cmd.Flags().GetBool("no-wait")
			return device.RestartAvds(names, nil, !noWait)
		},
	}
	addNoWaitFlag(cmd)
	return cmd
}
