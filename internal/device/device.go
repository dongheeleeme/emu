package device

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

	var emulators []types.RunningEmulator
	for _, line := range strings.Split(strings.TrimSpace(result.Stdout), "\n") {
		parts := strings.Fields(strings.TrimSpace(line))
		if len(parts) >= 2 && strings.HasPrefix(parts[0], "emulator-") {
			emulators = append(emulators, types.RunningEmulator{Serial: parts[0], State: parts[1]})
		}
	}

	// Resolve AVD names concurrently: each lookup is a separate adb round-trip.
	var wg sync.WaitGroup
	for i := range emulators {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			emulators[i].AvdName = GetAvdNameForSerial(emulators[i].Serial)
		}(i)
	}
	wg.Wait()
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

	if err := prompt.RequireTTY("Select emulator(s)"); err != nil {
		return nil, err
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

	if err := prompt.RequireTTY("Select one emulator"); err != nil {
		return "", err
	}
	ui.PrintRunningTable(running)
	idx, err := prompt.PromptSelectOne("Select one emulator", len(running))
	if err != nil {
		return "", err
	}
	return running[idx-1].Serial, nil
}

func PromptSelectAvd(avds []string, message string) (string, error) {
	if err := prompt.RequireTTY(message); err != nil {
		return "", err
	}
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
	if err := prompt.RequireTTY(message); err != nil {
		return nil, err
	}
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
	if failed > 0 {
		// Details were already printed per device; just make the exit code reflect it.
		return cliErrors.NewSilentError()
	}
	return nil
}

const (
	appearTimeout   = 90 * time.Second
	bootTimeout     = 3 * time.Minute
	shutdownTimeout = 30 * time.Second
	pollInterval    = 500 * time.Millisecond
)

// serialListed reports whether adb still lists the given serial in any state.
func serialListed(serial string) bool {
	adbBin, err := sdk.GetAdbBin()
	if err != nil {
		return false
	}
	result, err := exec.Run([]string{adbBin, "devices"}, exec.WithTimeout(5000))
	if err != nil {
		return false
	}
	for _, line := range strings.Split(result.Stdout, "\n") {
		if f := strings.Fields(line); len(f) >= 1 && f[0] == serial {
			return true
		}
	}
	return false
}

// IsBootCompleted reports whether the device has finished booting.
func IsBootCompleted(serial string) bool {
	adbBin, err := sdk.GetAdbBin()
	if err != nil {
		return false
	}
	result, err := exec.Run([]string{adbBin, "-s", serial, "shell", "getprop", "sys.boot_completed"}, exec.WithTimeout(5000))
	return err == nil && result.ReturnCode == 0 && strings.TrimSpace(result.Stdout) == "1"
}

// WaitForBoot blocks until sys.boot_completed=1 or the timeout elapses.
func WaitForBoot(serial string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if IsBootCompleted(serial) {
			return nil
		}
		time.Sleep(pollInterval * 2)
	}
	return cliErrors.NewCliError("%s did not finish booting within %s.", serial, timeout)
}

func tailFile(path string, maxLines int) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

type launch struct {
	avd     string
	done    <-chan error
	logPath string
}

func (l *launch) earlyExitError(err error) error {
	msg := fmt.Sprintf("Emulator process for '%s' exited before it came up", l.avd)
	if err != nil {
		msg += fmt.Sprintf(" (%v)", err)
	}
	if tail := tailFile(l.logPath, 8); tail != "" {
		msg += ":\n" + tail
	}
	return cliErrors.NewCliError("%s\nFull log: %s", msg, l.logPath)
}

// waitForLaunch waits for the emulator to register with adb and, when wait is
// true, to finish booting. Without wait it only watches briefly for an
// immediate crash so failures are never reported as success.
func waitForLaunch(l *launch, wait bool) error {
	if !wait {
		select {
		case err := <-l.done:
			return l.earlyExitError(err)
		case <-time.After(1500 * time.Millisecond):
			color.New(color.Bold, color.FgGreen).Printf("[ok] '%s' launched (not waiting for boot).\n", l.avd)
			return nil
		}
	}

	began := time.Now()
	var serial string
	deadline := began.Add(appearTimeout)
	for time.Now().Before(deadline) {
		select {
		case err := <-l.done:
			return l.earlyExitError(err)
		case <-time.After(pollInterval):
		}
		if s, running := IsAvdRunning(l.avd); running {
			serial = s
			break
		}
	}
	if serial == "" {
		return cliErrors.NewCliError("'%s' did not appear in adb within %s. Log: %s", l.avd, appearTimeout, l.logPath)
	}

	color.New(color.Faint).Printf("  %s is up as %s, waiting for boot to complete...\n", l.avd, serial)
	if err := WaitForBoot(serial, bootTimeout); err != nil {
		return err
	}
	color.New(color.Bold, color.FgGreen).Printf("[ok] '%s' is ready on %s (%s).\n", l.avd, serial, time.Since(began).Round(time.Second))
	return nil
}

// StartEmulators launches all given AVDs first and then waits for them, so
// booting several emulators takes about as long as booting the slowest one.
// Failures are printed per AVD and reflected in the returned error.
func StartEmulators(avds []string, extraArgs []string, wait bool) error {
	emulatorBin, err := sdk.GetEmulatorBin()
	if err != nil {
		return err
	}

	var launches []*launch
	failed := 0
	for _, avd := range avds {
		if serial, running := IsAvdRunning(avd); running {
			color.Yellow("[!] AVD '%s' is already running on %s", avd, serial)
			continue
		}

		args := append([]string{"-avd", avd}, extraArgs...)
		color.New(color.Bold, color.FgGreen).Printf("Starting '%s'...\n", avd)
		color.New(color.Faint).Printf("  → %s %s\n", emulatorBin, strings.Join(args, " "))

		logPath := filepath.Join(os.TempDir(), fmt.Sprintf("emu-%s.log", avd))
		done, err := exec.SpawnDetached(emulatorBin, args, logPath)
		if err != nil {
			ui.PrintError(err.Error())
			failed++
			continue
		}
		launches = append(launches, &launch{avd: avd, done: done, logPath: logPath})
	}

	for _, l := range launches {
		if err := waitForLaunch(l, wait); err != nil {
			ui.PrintError(err.Error())
			failed++
		}
	}
	if failed > 0 {
		return cliErrors.NewSilentError()
	}
	return nil
}

// StartEmulator starts a single AVD and waits for it to finish booting.
func StartEmulator(avdName string, extraArgs []string) error {
	return StartEmulators([]string{avdName}, extraArgs, true)
}

// StopEmulator asks the emulator to exit and waits until adb no longer lists it.
func StopEmulator(serial string) error {
	adbBin, err := sdk.GetAdbBin()
	if err != nil {
		return err
	}
	color.New(color.Bold, color.FgRed).Printf("Stopping %s...\n", serial)
	began := time.Now()
	result, err := exec.Run([]string{adbBin, "-s", serial, "emu", "kill"}, exec.WithTimeout(15000))
	if err != nil {
		return err
	}
	if result.ReturnCode != 0 {
		return cliErrors.NewCliError("Failed to stop %s: %s", serial, strings.TrimSpace(result.Stdout+result.Stderr))
	}

	deadline := began.Add(shutdownTimeout)
	for serialListed(serial) {
		if time.Now().After(deadline) {
			return cliErrors.NewCliError("%s is still running %s after the stop request.", serial, shutdownTimeout)
		}
		time.Sleep(300 * time.Millisecond)
	}
	color.Green("[ok] %s stopped (%s).", serial, time.Since(began).Round(100*time.Millisecond))
	return nil
}

// RestartAvds stops any of the given AVDs that are running (waiting for each to
// exit) and starts them all again with extraArgs.
func RestartAvds(avds []string, extraArgs []string, wait bool) error {
	running, err := GetRunningEmulators()
	if err != nil {
		return err
	}
	serialByAvd := make(map[string]string, len(running))
	for _, e := range running {
		serialByAvd[e.AvdName] = e.Serial
	}
	var toStart []string
	failed := 0
	for _, avd := range avds {
		if serial, ok := serialByAvd[avd]; ok {
			if err := StopEmulator(serial); err != nil {
				ui.PrintError(err.Error())
				failed++
				continue
			}
		}
		toStart = append(toStart, avd)
	}
	if err := StartEmulators(toStart, extraArgs, wait); err != nil {
		return err
	}
	if failed > 0 {
		return cliErrors.NewSilentError()
	}
	return nil
}

func findAvd(avds []string, name string) (string, bool) {
	for _, a := range avds {
		if a == name {
			return a, true
		}
	}
	var match string
	for _, a := range avds {
		if strings.EqualFold(a, name) {
			if match != "" {
				return "", false // ambiguous
			}
			match = a
		}
	}
	return match, match != ""
}

// ResolveAvds turns CLI args into existing AVD names (case-insensitive when
// unambiguous), or prompts for a multi-selection when no args are given.
func ResolveAvds(args []string, promptMsg string) ([]string, error) {
	avds, err := GetAvdNames()
	if err != nil {
		return nil, err
	}
	if len(avds) == 0 {
		return nil, cliErrors.NewCliError("No AVDs found. Create one with: emu create")
	}
	if len(args) == 0 {
		return PromptSelectAvdsMulti(avds, promptMsg)
	}
	seen := map[string]bool{}
	var names []string
	for _, arg := range args {
		name, ok := findAvd(avds, arg)
		if !ok {
			return nil, cliErrors.NewCliError("AVD '%s' not found.\nAvailable: %s", arg, strings.Join(avds, ", "))
		}
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	return names, nil
}

// ResolveRunning turns CLI args (AVD names or serials) into running emulators,
// or prompts for a multi-selection when no args are given and all is false.
func ResolveRunning(args []string, all bool, promptMsg string) ([]types.RunningEmulator, error) {
	running, err := GetRunningEmulators()
	if err != nil {
		return nil, err
	}
	if len(running) == 0 {
		return nil, cliErrors.NewCliError("No running emulators found.")
	}
	if all {
		return running, nil
	}
	if len(args) > 0 {
		seen := map[string]bool{}
		var out []types.RunningEmulator
		for _, arg := range args {
			found := false
			for _, e := range running {
				if strings.EqualFold(e.AvdName, arg) || e.Serial == arg {
					found = true
					if !seen[e.Serial] {
						seen[e.Serial] = true
						out = append(out, e)
					}
				}
			}
			if !found {
				return nil, cliErrors.NewCliError("No running emulator matching '%s'.", arg)
			}
		}
		return out, nil
	}
	if len(running) == 1 {
		return running, nil
	}
	if err := prompt.RequireTTY(promptMsg); err != nil {
		return nil, err
	}
	ui.PrintRunningTable(running)
	indices, err := prompt.PromptMultiSelect(promptMsg, len(running))
	if err != nil {
		return nil, err
	}
	out := make([]types.RunningEmulator, len(indices))
	for i, idx := range indices {
		out[i] = running[idx-1]
	}
	return out, nil
}
