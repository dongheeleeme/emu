package cmd

import (
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
	cliErrors "github.com/stringdong/emu/internal/errors"
)

func newRestartCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "restart [name]",
		Short: "Restart emulator(s) (stop -> start). Supports multi-select.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			running, err := device.GetRunningEmulators()
			if err != nil {
				return err
			}

			var names []string
			if len(args) > 0 {
				name := args[0]
				found := false
				for _, e := range running {
					if e.AvdName == name || e.Serial == name {
						found = true
						break
					}
				}
				if !found {
					return cliErrors.NewCliError("Emulator '%s' is not running.", name)
				}
				names = []string{name}
			} else {
				if len(running) == 0 {
					return cliErrors.NewCliError("No running emulators to restart. Use 'start' instead.")
				}
				serials, err := device.ResolveSerials("")
				if err != nil {
					return err
				}
				serialToAvd := make(map[string]string)
				for _, e := range running {
					serialToAvd[e.Serial] = e.AvdName
				}
				for _, s := range serials {
					if avd, ok := serialToAvd[s]; ok {
						names = append(names, avd)
					} else {
						names = append(names, s)
					}
				}
			}

			for _, avdName := range names {
				if serial, running := device.IsAvdRunning(avdName); running {
					if err := device.StopEmulator(serial); err != nil {
						return err
					}
					color.New(color.Faint).Println("Waiting for emulator to fully shut down...")
					time.Sleep(3 * time.Second)
				}
				if err := device.StartEmulator(avdName, nil); err != nil {
					return err
				}
			}
			return nil
		},
	}
}
