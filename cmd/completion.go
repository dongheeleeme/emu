package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	cliErrors "github.com/stringdong/emu/internal/errors"
)

const bashCompletion = `_emu_completions() {
  local cur prev commands
  COMPREPLY=()
  cur="${COMP_WORDS[COMP_CWORD]}"
  prev="${COMP_WORDS[COMP_CWORD-1]}"

  commands="create delete list start stop restart cold wipe screenshot install app toggle log doctor completion"
  app_commands="current info list kill start restart clear clear-restart uninstall deep-link grant revoke"
  toggle_commands="layout-bounds"

  case "${COMP_WORDS[1]}" in
    app)
      COMPREPLY=( $(compgen -W "${app_commands}" -- "${cur}") )
      return 0
      ;;
    toggle)
      COMPREPLY=( $(compgen -W "${toggle_commands}" -- "${cur}") )
      return 0
      ;;
    completion)
      COMPREPLY=( $(compgen -W "bash zsh fish" -- "${cur}") )
      return 0
      ;;
  esac

  if [ "${COMP_CWORD}" -eq 1 ]; then
    COMPREPLY=( $(compgen -W "${commands}" -- "${cur}") )
  fi
}
complete -F _emu_completions emu`

const zshCompletion = `# emu shell completion - add to .zshrc (after compinit)

_emu() {
  local -a commands app_commands toggle_commands

  commands=(
    'create:Create a new AVD'
    'delete:Delete AVD(s)'
    'list:List all AVDs'
    'start:Start emulator(s)'
    'stop:Stop emulator(s)'
    'restart:Restart emulator(s)'
    'cold:Cold boot emulator(s)'
    'wipe:Wipe data and start'
    'screenshot:Capture screenshot(s)'
    'install:Install an APK'
    'app:App management commands'
    'toggle:Toggle developer options'
    'log:Stream app logs'
    'doctor:Check environment'
    'completion:Generate shell completions'
  )

  app_commands=(
    'current:Show foreground app'
    'info:Show app info'
    'list:List installed apps'
    'kill:Force-stop app'
    'start:Start app'
    'restart:Restart app'
    'clear:Clear app data'
    'clear-restart:Clear data and restart'
    'uninstall:Uninstall app'
    'deep-link:Open a deep link URI'
    'grant:Grant a permission'
    'revoke:Revoke a permission'
  )

  toggle_commands=(
    'layout-bounds:Toggle layout bounds'
  )

  case "$words[2]" in
    app)
      _describe 'app command' app_commands
      ;;
    toggle)
      _describe 'toggle command' toggle_commands
      ;;
    completion)
      _values 'shell' bash zsh fish
      ;;
    *)
      _describe 'command' commands
      ;;
  esac
}

compdef _emu emu`

const fishCompletion = `# Fish completions for emu
complete -c emu -e

# Top-level commands
complete -c emu -n '__fish_use_subcommand' -a create -d 'Create a new AVD'
complete -c emu -n '__fish_use_subcommand' -a delete -d 'Delete AVD(s)'
complete -c emu -n '__fish_use_subcommand' -a list -d 'List all AVDs'
complete -c emu -n '__fish_use_subcommand' -a start -d 'Start emulator(s)'
complete -c emu -n '__fish_use_subcommand' -a stop -d 'Stop emulator(s)'
complete -c emu -n '__fish_use_subcommand' -a restart -d 'Restart emulator(s)'
complete -c emu -n '__fish_use_subcommand' -a cold -d 'Cold boot emulator(s)'
complete -c emu -n '__fish_use_subcommand' -a wipe -d 'Wipe data and start'
complete -c emu -n '__fish_use_subcommand' -a screenshot -d 'Capture screenshot(s)'
complete -c emu -n '__fish_use_subcommand' -a install -d 'Install an APK'
complete -c emu -n '__fish_use_subcommand' -a app -d 'App management commands'
complete -c emu -n '__fish_use_subcommand' -a toggle -d 'Toggle developer options'
complete -c emu -n '__fish_use_subcommand' -a log -d 'Stream app logs'
complete -c emu -n '__fish_use_subcommand' -a doctor -d 'Check environment'
complete -c emu -n '__fish_use_subcommand' -a completion -d 'Generate shell completions'

# App subcommands
complete -c emu -n '__fish_seen_subcommand_from app' -a current -d 'Show foreground app'
complete -c emu -n '__fish_seen_subcommand_from app' -a info -d 'Show app info'
complete -c emu -n '__fish_seen_subcommand_from app' -a list -d 'List installed apps'
complete -c emu -n '__fish_seen_subcommand_from app' -a kill -d 'Force-stop app'
complete -c emu -n '__fish_seen_subcommand_from app' -a start -d 'Start app'
complete -c emu -n '__fish_seen_subcommand_from app' -a restart -d 'Restart app'
complete -c emu -n '__fish_seen_subcommand_from app' -a clear -d 'Clear app data'
complete -c emu -n '__fish_seen_subcommand_from app' -a clear-restart -d 'Clear data and restart'
complete -c emu -n '__fish_seen_subcommand_from app' -a uninstall -d 'Uninstall app'
complete -c emu -n '__fish_seen_subcommand_from app' -a deep-link -d 'Open a deep link URI'
complete -c emu -n '__fish_seen_subcommand_from app' -a grant -d 'Grant a permission'
complete -c emu -n '__fish_seen_subcommand_from app' -a revoke -d 'Revoke a permission'

# Toggle subcommands
complete -c emu -n '__fish_seen_subcommand_from toggle' -a layout-bounds -d 'Toggle layout bounds'

# Completion subcommands
complete -c emu -n '__fish_seen_subcommand_from completion' -a 'bash zsh fish' -d 'Shell type'`

func newCompletionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "completion <shell>",
		Short: "Generate shell completion script",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				fmt.Println(bashCompletion)
			case "zsh":
				fmt.Println(zshCompletion)
			case "fish":
				fmt.Println(fishCompletion)
			default:
				return cliErrors.NewCliError("Unsupported shell: %s. Use bash, zsh, or fish.", args[0])
			}
			return nil
		},
	}
}
