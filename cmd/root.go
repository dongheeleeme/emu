package cmd

import (
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/cmd/app"
	"github.com/stringdong/emu/cmd/toggle"
)

var Version = "dev"

func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:     "emu",
		Short:   "Android Emulator Wrapper CLI",
		Version: Version,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
		SilenceErrors: true,
		SilenceUsage:  true,
	}

	root.AddCommand(
		newCreateCmd(),
		newDeleteCmd(),
		newListCmd(),
		newStartCmd(),
		newStopCmd(),
		newRestartCmd(),
		newColdCmd(),
		newWipeCmd(),
		newScreenshotCmd(),
		newInstallCmd(),
		app.NewAppCmd(),
		toggle.NewToggleCmd(),
		newLogCmd(),
		newDoctorCmd(),
		newCompletionCmd(),
	)

	registerSerialCompletion(root)
	return root
}
