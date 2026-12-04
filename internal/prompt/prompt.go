package prompt

import (
	"fmt"
	"os"

	"github.com/AlecAivazis/survey/v2"
	cliErrors "github.com/stringdong/emu/internal/errors"
	"github.com/stringdong/emu/internal/selection"
	"golang.org/x/term"
)

// IsInteractive reports whether both stdin and stdout are terminals.
func IsInteractive() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

// requireTTY fails fast with an actionable message instead of letting the
// prompt library die with a raw "EOF" when there is no terminal.
// RequireTTY lets callers fail before printing a selection table they can't prompt for.
func RequireTTY(message string) error { return requireTTY(message) }

func requireTTY(message string) error {
	if IsInteractive() {
		return nil
	}
	return cliErrors.NewCliError("Cannot prompt (%s): not running in a terminal.\nPass the target explicitly (name, package, --serial) or use --yes to skip confirmations.", message)
}

func wrapErr(err error) error {
	if err != nil {
		// survey returns terminal.InterruptErr on Ctrl+C
		if err.Error() == "interrupt" || err.Error() == "prompt canceled" {
			return cliErrors.ErrUserCancelled
		}
	}
	return err
}

func PromptMultiSelect(message string, maxVal int) ([]int, error) {
	if err := requireTTY(message); err != nil {
		return nil, err
	}
	fmt.Println(selection.MultiSelectHint())
	for {
		var raw string
		err := survey.AskOne(&survey.Input{
			Message: fmt.Sprintf("%s (1-%d)", message, maxVal),
		}, &raw)
		if err != nil {
			return nil, wrapErr(err)
		}
		indices, err := selection.ParseMultiSelection(raw, maxVal)
		if err != nil {
			fmt.Println(err.Error() + " — try again.")
			continue
		}
		return indices, nil
	}
}

func PromptSelectOne(message string, maxVal int) (int, error) {
	if err := requireTTY(message); err != nil {
		return 0, err
	}
	for {
		indices, err := PromptMultiSelect(message, maxVal)
		if err != nil {
			return 0, err
		}
		if len(indices) == 1 {
			return indices[0], nil
		}
		fmt.Println("Please select exactly one item.")
	}
}

func PromptConfirm(message string) (bool, error) {
	if err := requireTTY(message); err != nil {
		return false, err
	}
	var result bool
	err := survey.AskOne(&survey.Confirm{
		Message: message,
		Default: false,
	}, &result)
	if err != nil {
		return false, wrapErr(err)
	}
	return result, nil
}

func PromptInput(message string, defaultVal string) (string, error) {
	if err := requireTTY(message); err != nil {
		return "", err
	}
	var result string
	err := survey.AskOne(&survey.Input{
		Message: message,
		Default: defaultVal,
	}, &result)
	if err != nil {
		return "", wrapErr(err)
	}
	return result, nil
}

func PromptSelectFromList(message string, choices []string) (string, error) {
	if err := requireTTY(message); err != nil {
		return "", err
	}
	options := make([]string, len(choices))
	for i, c := range choices {
		options[i] = fmt.Sprintf("%d. %s", i+1, c)
	}
	var selected string
	err := survey.AskOne(&survey.Select{
		Message: message,
		Options: options,
	}, &selected)
	if err != nil {
		return "", wrapErr(err)
	}
	// Extract the original choice value by finding the index
	for i, opt := range options {
		if opt == selected {
			return choices[i], nil
		}
	}
	return selected, nil
}

// PromptSelectFiltered shows a scrollable list that can be narrowed by typing.
// Use it for long lists where a numbered table would be unwieldy.
func PromptSelectFiltered(message string, options []string, pageSize int) (string, error) {
	if err := requireTTY(message); err != nil {
		return "", err
	}
	var selected string
	err := survey.AskOne(&survey.Select{
		Message:  message + " (type to filter)",
		Options:  options,
		PageSize: pageSize,
	}, &selected)
	if err != nil {
		return "", wrapErr(err)
	}
	return selected, nil
}
