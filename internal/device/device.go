package device

import (
	"fmt"
	"strings"
	"time"

	"github.com/fatih/color"
	cliErrors "github.com/stringdong/emu/internal/errors"
	"github.com/stringdong/emu/internal/exec"
	"github.com/stringdong/emu/internal/prompt"
	"github.com/stringdong/emu/internal/sdk"
	"github.com/stringdong/emu/internal/types"
	"github.com/stringdong/emu/internal/ui"
)

func GetAvdNames() ([]string, error) {
	emulatorBin, err := sdk.GetEmulatorBin()
	if err != nil {
		return nil, err
	}
	result, err := exec.Run([]string{emulatorBin, "-list-avds"})
	if err != nil {
		return nil, err
	}
	if result.ReturnCode != 0 {
		return nil, nil
	}
	var names []string
	for _, line := range strings.Split(strings.TrimSpace(result.Stdout), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			names = append(names, line)
		}
	}
	return names, nil
}

func GetAvdNameForSerial(serial string) string {
	adbBin, err := sdk.GetAdbBin()
	if err != nil {
		return "unknown"
	}
	result, err := exec.Run([]string{adbBin, "-s", serial, "emu", "avd", "name"}, exec.WithTimeout(5000))
	if err != nil || result.ReturnCode != 0 || strings.TrimSpace(result.Stdout) == "" {
		return "unknown"
	}
	lines := strings.Split(strings.TrimSpace(result.Stdout), "\n")
	return strings.TrimSpace(lines[0])
}

func GetRunningEmulators() ([]types.RunningEmulator, error) {
	adbBin, err := sdk.GetAdbBin()
	if err != nil {
		return nil, err
	}
	result, err := exec.Run([]string{adbBin, "devices"})
	if err != nil {
		return nil, err
	}
	if result.ReturnCode != 0 {
		return nil, nil
	}

	lines := strings.Split(strings.TrimSpace(result.Stdout), "\n")
	if len(lines) <= 1 {
		return nil, nil
	}

	var emulators []types.RunningEmulator
	for _, line := range lines[1:] {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) >= 2 && strings.HasPrefix(parts[0], "emulator-") {
			serial := parts[0]
			state := parts[1]
			avdName := GetAvdNameForSerial(serial)
			emulators = append(emulators, types.RunningEmulator{
				Serial:  serial,
				State:   state,
				AvdName: avdName,
			})
		}
	}
	return emulators, nil
}

func IsAvdRunning(avdName string) (string, bool) {
	emulators, err := GetRunningEmulators()
	if err != nil {
		return "", false
	}
	for _, emu := range emulators {
		if emu.AvdName == avdName {
			return emu.Serial, true
		}
	}
	return "", false
}

func ResolveSerials(serial string) ([]string, error) {
	if serial != "" {
		return []string{serial}, nil
	}

	running, err := GetRunningEmulators()
	if err != nil {
		return nil, err
	}
	if len(running) == 0 {
		return nil, cliErrors.NewCliError("No running emulators found.")
	}
	if len(running) == 1 {
		return []string{running[0].Serial}, nil
	}

	ui.PrintRunningTable(running)
	indices, err := prompt.PromptMultiSelect("Select emulator(s)", len(running))
	if err != nil {
		return nil, err
	}
	serials := make([]string, len(indices))
	for i, idx := range indices {
		serials[i] = running[idx-1].Serial
	}
	return serials, nil
}

func ResolveSerialSingle(serial string) (string, error) {
	if serial != "" {
		return serial, nil
	}

	running, err := GetRunningEmulators()
	if err != nil {
		return "", err
	}
	if len(running) == 0 {
		return "", cliErrors.NewCliError("No running emulators found.")
	}
	if len(running) == 1 {
		return running[0].Serial, nil
	}

	ui.PrintRunningTable(running)
	idx, err := prompt.PromptSelectOne("Select one emulator", len(running))
	if err != nil {
		return "", err
	}
	return running[idx-1].Serial, nil
}

func PromptSelectAvd(avds []string, message string) (string, error) {
	emulators, _ := GetRunningEmulators()
	runningNames := make(map[string]bool)
	for _, e := range emulators {
		runningNames[e.AvdName] = true
	}
	ui.PrintAvdTable(avds, runningNames)
	idx, err := prompt.PromptSelectOne(message, len(avds))
	if err != nil {
		return "", err
	}
	return avds[idx-1], nil
}

func PromptSelectAvdsMulti(avds []string, message string) ([]string, error) {
	emulators, _ := GetRunningEmulators()
	runningNames := make(map[string]bool)
	for _, e := range emulators {
		runningNames[e.AvdName] = true
	}
	ui.PrintAvdTable(avds, runningNames)
	indices, err := prompt.PromptMultiSelect(message, len(avds))
	if err != nil {
		return nil, err
	}
	names := make([]string, len(indices))
	for i, idx := range indices {
		names[i] = avds[idx-1]
	}
	return names, nil
}

func ForEachDevice(serials []string, fn func(serial string) error) error {
	multi := len(serials) > 1
	succeeded := 0
	failed := 0

	for i, serial := range serials {
		if multi {
			avdName := GetAvdNameForSerial(serial)
			ui.PrintDeviceRule(serial, avdName, i+1, len(serials))
		}
		if err := fn(serial); err != nil {
			failed++
			if !multi {
				return err
			}
			ui.PrintError(err.Error())
		} else {
			succeeded++
		}
	}

	if multi {
		ui.PrintSummary(succeeded, failed)
	}
	return nil
}

func StartEmulator(avdName string, extraArgs []string) error {
	if serial, running := IsAvdRunning(avdName); running {
		color.Yellow("[!] AVD '%s' is already running on %s", avdName, serial)
		return nil
	}

	emulatorBin, err := sdk.GetEmulatorBin()
	if err != nil {
		return err
	}

	args := append([]string{"-avd", avdName}, extraArgs...)
	cmdStr := fmt.Sprintf("%s %s", emulatorBin, strings.Join(args, " "))
	color.New(color.Bold, color.FgGreen).Printf("Starting '%s'...\n", avdName)
	color.New(color.Faint).Printf("  → %s\n", cmdStr)

	if err := exec.SpawnDetached(emulatorBin, args); err != nil {
		return err
	}

	// Poll up to 30 seconds for the emulator to appear
	for attempt := 0; attempt < 15; attempt++ {
		time.Sleep(2 * time.Second)
		if _, running := IsAvdRunning(avdName); running {
			color.New(color.Bold, color.FgGreen).Printf("[ok] '%s' is now running!\n", avdName)
			return nil
		}
	}

	color.Yellow("[..] '%s' is still booting. It may take a moment to appear in adb devices.", avdName)
	return nil
}

func StopEmulator(serial string) error {
	adbBin, err := sdk.GetAdbBin()
	if err != nil {
		return err
	}
	color.New(color.Bold, color.FgRed).Printf("Stopping %s...\n", serial)
	_, err = exec.Run([]string{adbBin, "-s", serial, "emu", "kill"}, exec.WithTimeout(15000))
	if err != nil {
		return err
	}
	color.Green("[ok] %s stopped.", serial)
	return nil
}
