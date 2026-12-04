package cmd

import (
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
)

func newColdCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "cold [name...]",
		Short:             "Cold boot emulator(s) (ignore snapshots). Supports multi-select.",
		ValidArgsFunction: completeAvdNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			names, err := device.ResolveAvds(args, "Cold boot which AVD(s)?")
			if err != nil {
				return err
			}
			noWait, _ := cmd.Flags().GetBool("no-wait")
			return device.RestartAvds(names, []string{"-no-snapshot-load"}, !noWait)
		},
	}
	addNoWaitFlag(cmd)
	return cmd
}
