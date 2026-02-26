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
	"github.com/stringdong/emu/internal/exec"
	"github.com/stringdong/emu/internal/prompt"
	"github.com/stringdong/emu/internal/sdk"
)

func newDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete [name]",
		Short: "Delete AVD(s). Supports multi-select.",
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
				names, err = device.PromptSelectAvdsMulti(avds, "Delete which AVD(s)?")
				if err != nil {
					return err
				}
			}

			color.New(color.Bold, color.FgRed).Printf("\n[!] Will permanently delete: %s\n", strings.Join(names, ", "))
			confirmed, err := prompt.PromptConfirm("Are you sure?")
			if err != nil {
				return err
			}
			if !confirmed {
				color.Yellow("Aborted.")
				return nil
			}

			avdMgr, err := sdk.GetAvdManagerBin()
			if err != nil {
				return err
			}

			succeeded, failed := 0, 0
			multi := len(names) > 1

			for _, avdName := range names {
				if serial, running := device.IsAvdRunning(avdName); running {
					color.Yellow("[!] '%s' is running — stopping first...", avdName)
					_ = device.StopEmulator(serial)
					time.Sleep(3 * time.Second)
				}

				color.New(color.Bold, color.FgRed).Printf("Deleting '%s'...\n", avdName)
				result, err := exec.Run([]string{avdMgr, "delete", "avd", "-n", avdName}, exec.WithTimeout(15000))
				if err != nil {
					failed++
					if !multi {
						return err
					}
					fmt.Fprintf(os.Stderr, "%s %v\n", color.New(color.Bold, color.FgRed).Sprint("Error:"), err)
					continue
				}
				if result.ReturnCode != 0 {
					failed++
					msg := fmt.Sprintf("Failed to delete AVD '%s':\n%s", avdName, strings.TrimSpace(result.Stdout+"\n"+result.Stderr))
					if !multi {
						return cliErrors.NewCliError("%s", msg)
					}
					fmt.Fprintf(os.Stderr, "%s %s\n", color.New(color.Bold, color.FgRed).Sprint("Error:"), msg)
					continue
				}

				succeeded++
				color.New(color.Bold, color.FgGreen).Printf("[ok] '%s' deleted.\n", avdName)
			}

			if multi {
				color.New(color.Faint).Printf("\nDone: %d deleted, %d failed.\n", succeeded, failed)
			}
			return nil
		},
	}
}
