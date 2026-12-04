package cmd

import (
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
	cliErrors "github.com/stringdong/emu/internal/errors"
	"github.com/stringdong/emu/internal/prompt"
)

func newWipeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "wipe [name...]",
		Short:             "Wipe user data and start emulator(s). Supports multi-select.",
		ValidArgsFunction: completeAvdNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			names, err := device.ResolveAvds(args, "Wipe & start which AVD(s)?")
			if err != nil {
				return err
			}

			yes, _ := cmd.Flags().GetBool("yes")
			if !yes {
				color.New(color.Bold, color.FgYellow).Printf("[!] This will erase all user data for: %s\n", strings.Join(names, ", "))
				confirmed, err := prompt.PromptConfirm("Are you sure?")
				if err != nil {
					return err
				}
				if !confirmed {
					color.New(color.Faint).Println("Cancelled.")
					return cliErrors.ErrUserCancelled
				}
			}

			noWait, _ := cmd.Flags().GetBool("no-wait")
			return device.RestartAvds(names, []string{"-wipe-data"}, !noWait)
		},
	}
	addNoWaitFlag(cmd)
	addYesFlag(cmd)
	return cmd
}
