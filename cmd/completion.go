package cmd

import (
	"os"

	"github.com/spf13/cobra"
	cliErrors "github.com/stringdong/emu/internal/errors"
)

func newCompletionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "completion <bash|zsh|fish|powershell>",
		Short: "Generate shell completion script (completes AVD names, serials and packages)",
		Long: `Generate a shell completion script. Completion is dynamic: AVD names, running
emulator serials and installed package names are looked up when you press <TAB>.

  bash (needs the bash-completion package):
    source <(emu completion bash)
  zsh (add to ~/.zshrc after compinit):
    source <(emu completion zsh)
  fish:
    emu completion fish > ~/.config/fish/completions/emu.fish
  powershell:
    emu completion powershell | Out-String | Invoke-Expression`,
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
		RunE: func(cmd *cobra.Command, args []string) error {
			root := cmd.Root()
			switch args[0] {
			case "bash":
				return root.GenBashCompletionV2(os.Stdout, true)
			case "zsh":
				return root.GenZshCompletion(os.Stdout)
			case "fish":
				return root.GenFishCompletion(os.Stdout, true)
			case "powershell":
				return root.GenPowerShellCompletionWithDesc(os.Stdout)
			default:
				return cliErrors.NewCliError("Unsupported shell: %s. Use bash, zsh, fish, or powershell.", args[0])
			}
		},
	}
}
