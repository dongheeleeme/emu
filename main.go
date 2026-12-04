package main

import (
	goerrors "errors"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/stringdong/emu/cmd"
	cliErrors "github.com/stringdong/emu/internal/errors"
)

func main() {
	root := cmd.NewRootCmd()
	if err := root.Execute(); err != nil {
		var cancelErr *cliErrors.UserCancelledError
		if goerrors.As(err, &cancelErr) {
			os.Exit(0)
		}
		var cliErr *cliErrors.CliError
		if goerrors.As(err, &cliErr) {
			if cliErr.Silent {
				os.Exit(cliErr.ExitCode)
			}
			fmt.Fprintf(os.Stderr, "%s %s\n", color.New(color.Bold, color.FgRed).Sprint("Error:"), cliErr.Message)
			os.Exit(cliErr.ExitCode)
		}
		// Cobra arg validation errors — show as a friendly error
		errMsg := err.Error()
		if strings.Contains(errMsg, "arg(s)") || strings.Contains(errMsg, "requires") ||
			strings.Contains(errMsg, "unknown command") || strings.Contains(errMsg, "unknown flag") {
			fmt.Fprintf(os.Stderr, "%s %s\n", color.New(color.Bold, color.FgRed).Sprint("Error:"), errMsg)
			fmt.Fprintf(os.Stderr, "Run '%s --help' for usage.\n", color.New(color.Bold).Sprint("emu <command>"))
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "%s %v\n", color.New(color.Bold, color.FgRed).Sprint("Unexpected error:"), err)
		os.Exit(1)
	}
}
