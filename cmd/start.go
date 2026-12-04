package cmd

import (
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
)

func addNoWaitFlag(cmd *cobra.Command) {
	cmd.Flags().Bool("no-wait", false, "Return as soon as the emulator is launched instead of waiting for boot to complete")
}

func addYesFlag(cmd *cobra.Command) {
	cmd.Flags().BoolP("yes", "y", false, "Skip the confirmation prompt")
}

func newStartCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "start [name...]",
		Short:             "Start emulator(s) and wait until booted. Supports multi-select.",
		ValidArgsFunction: completeAvdNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			names, err := device.ResolveAvds(args, "Start which AVD(s)?")
			if err != nil {
				return err
			}
			noWait, _ := cmd.Flags().GetBool("no-wait")
			return device.StartEmulators(names, nil, !noWait)
		},
	}
	addNoWaitFlag(cmd)
	return cmd
}
