package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
	cliErrors "github.com/stringdong/emu/internal/errors"
	"github.com/stringdong/emu/internal/exec"
	"github.com/stringdong/emu/internal/prompt"
	"github.com/stringdong/emu/internal/sdk"
)

func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "delete [name...]",
		Short:             "Delete AVD(s). Supports multi-select.",
		ValidArgsFunction: completeAvdNames,
		RunE: func(cmd *cobra.Command, args []string) error {
			names, err := device.ResolveAvds(args, "Delete which AVD(s)?")
			if err != nil {
				return err
			}

			color.New(color.Bold, color.FgRed).Printf("\n[!] Will permanently delete: %s\n", strings.Join(names, ", "))
			if yes, _ := cmd.Flags().GetBool("yes"); !yes {
				confirmed, err := prompt.PromptConfirm("Are you sure?")
				if err != nil {
					return err
				}
				if !confirmed {
					color.Yellow("Aborted.")
					return nil
				}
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
					if err := device.StopEmulator(serial); err != nil {
						failed++
						fmt.Fprintf(os.Stderr, "%s %v\n", color.New(color.Bold, color.FgRed).Sprint("Error:"), err)
						continue
					}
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
			if failed > 0 {
				return cliErrors.NewSilentError()
			}
			return nil
		},
	}
	addYesFlag(cmd)
	return cmd
}
