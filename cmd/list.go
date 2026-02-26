package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
)

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all AVDs with running status",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			avds, err := device.GetAvdNames()
			if err != nil {
				return err
			}
			running, err := device.GetRunningEmulators()
			if err != nil {
				return err
			}

			runningMap := make(map[string]string)
			for _, emu := range running {
				runningMap[emu.AvdName] = emu.Serial
			}

			if len(avds) == 0 {
				color.Yellow("No AVDs found.")
				fmt.Println(" Create one in Android Studio or via avdmanager.")
				return nil
			}

			bold := color.New(color.Bold)
			dim := color.New(color.Faint)
			boldGreen := color.New(color.Bold, color.FgGreen)

			t := table.NewWriter()
			t.SetOutputMirror(os.Stdout)
			t.SetStyle(table.StyleLight)
			t.Style().Options.DrawBorder = false
			t.Style().Options.SeparateRows = false
			t.Style().Options.SeparateColumns = true
			t.Style().Options.SeparateHeader = true
			t.AppendHeader(table.Row{
				bold.Sprint("#"),
				bold.Sprint("AVD Name"),
				bold.Sprint("Status"),
				bold.Sprint("Serial"),
			})

			for i, avd := range avds {
				serial, isRunning := runningMap[avd]
				status := dim.Sprint("- Stopped")
				serialStr := dim.Sprint("-")
				if isRunning {
					status = boldGreen.Sprint("+ Running")
					serialStr = dim.Sprint(serial)
				}
				t.AppendRow(table.Row{i + 1, avd, status, serialStr})
			}

			fmt.Println()
			color.New(color.Bold, color.FgCyan).Println("Android Virtual Devices")
			t.Render()
			fmt.Println()
			dim.Printf("Total: %d AVD(s), %d running\n", len(avds), len(running))
			return nil
		},
	}
}
