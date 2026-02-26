package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
	cliErrors "github.com/stringdong/emu/internal/errors"
	"github.com/stringdong/emu/internal/prompt"
)

func newWipeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "wipe [name]",
		Short: "Wipe user data and start emulator(s). Supports multi-select.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			avds, err := device.GetAvdNames()
			if err != nil {
				return err
			}
			if len(avds) == 0 {
				return cliErrors.NewCliError("No AVDs found.")
			}

			var names []string
			if len(args) > 0 {
				name := args[0]
				found := false
				for _, a := range avds {
					if a == name {
						found = true
						break
					}
				}
				if !found {
					return cliErrors.NewCliError("AVD '%s' not found.", name)
				}
				names = []string{name}
			} else {
				names, err = device.PromptSelectAvdsMulti(avds, "Wipe & start which AVD(s)?")
				if err != nil {
					return err
				}
			}

			color.New(color.Bold, color.FgYellow).Printf("[!] This will erase all user data for: %s\n", strings.Join(names, ", "))
			confirmed, err := prompt.PromptConfirm("Are you sure?")
			if err != nil {
				return err
			}
			if !confirmed {
				color.New(color.Faint).Println("Cancelled.")
				return cliErrors.ErrUserCancelled
			}

			for _, avdName := range names {
				if serial, running := device.IsAvdRunning(avdName); running {
					if err := device.StopEmulator(serial); err != nil {
						return err
					}
					time.Sleep(3 * time.Second)
				}
				if err := device.StartEmulator(avdName, []string{"-wipe-data"}); err != nil {
					fmt.Fprintf(os.Stderr, "Error starting %s: %v\n", avdName, err)
				}
			}
			return nil
		},
	}
}
