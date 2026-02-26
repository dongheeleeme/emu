package toggle

import "github.com/spf13/cobra"

func NewToggleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "toggle",
		Short: "Quick toggle commands for developer options.",
	}
	cmd.AddCommand(newLayoutBoundsCmd())
	return cmd
}
