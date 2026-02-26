package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
	cliErrors "github.com/stringdong/emu/internal/errors"
)

func newStartCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "start [name]",
		Short: "Start emulator(s). Supports multi-select.",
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
					return cliErrors.NewCliError("AVD '%s' not found.\nAvailable: %s", name, strings.Join(avds, ", "))
				}
				names = []string{name}
			} else {
				names, err = device.PromptSelectAvdsMulti(avds, "Start which AVD(s)?")
				if err != nil {
					return err
				}
			}

			for _, avdName := range names {
				if err := device.StartEmulator(avdName, nil); err != nil {
					fmt.Fprintf(os.Stderr, "Error starting %s: %v\n", avdName, err)
				}
			}
			return nil
		},
	}
}
