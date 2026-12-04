package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	goexec "os/exec"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/cmd/app"
	"github.com/stringdong/emu/internal/device"
	cliErrors "github.com/stringdong/emu/internal/errors"
	"github.com/stringdong/emu/internal/exec"
	"github.com/stringdong/emu/internal/sdk"
)

var validLevels = []string{"V", "D", "I", "W", "E", "F"}

var logcatRe = regexp.MustCompile(`^(\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}\.\d{3})\s+\d+\s+\d+\s+([VDIWEF])\s+(.+?)\s*:\s(.*)$`)

type levelStyle struct {
	badge func(a ...interface{}) string
	tag   func(a ...interface{}) string
	msg   func(a ...interface{}) string
}

var levelStyles = map[string]levelStyle{
	"V": {color.New(color.BgWhite, color.FgBlack).Sprint, color.New(color.Faint).Sprint, color.New(color.Faint).Sprint},
	"D": {color.New(color.BgBlue, color.FgWhite).Sprint, color.New(color.FgBlue).Sprint, color.New(color.FgWhite).Sprint},
	"I": {color.New(color.BgGreen, color.FgBlack).Sprint, color.New(color.FgGreen).Sprint, color.New(color.FgWhite).Sprint},
	"W": {color.New(color.BgYellow, color.FgBlack).Sprint, color.New(color.FgYellow).Sprint, color.New(color.FgYellow).Sprint},
	"E": {color.New(color.BgRed, color.FgWhite).Sprint, color.New(color.FgRed).Sprint, color.New(color.FgRed).Sprint},
	"F": {color.New(color.BgHiRed, color.FgWhite).Sprint, color.New(color.FgHiRed).Sprint, color.New(color.FgHiRed, color.Bold).Sprint},
}

func formatLogLine(line, lastLevel string) (string, string) {
	m := logcatRe.FindStringSubmatch(line)
	if m == nil {
		style, ok := levelStyles[lastLevel]
		if !ok {
			style = levelStyles["D"]
		}
		return style.msg(line), lastLevel
	}

	timestamp, level, tag, message := m[1], m[2], m[3], m[4]
	style, ok := levelStyles[level]
	if !ok {
		style = levelStyles["D"]
	}

	dim := color.New(color.Faint)
	out := fmt.Sprintf("%s %s %s %s",
		dim.Sprint(timestamp),
		style.badge(fmt.Sprintf(" %s ", level)),
		style.tag(fmt.Sprintf("%-24s", strings.TrimSpace(tag))),
		style.msg(message),
	)
	return out, level
}

func buildFilterArgs(level, tag string) []string {
	level = strings.ToUpper(level)
	if level != "" && tag != "" {
		return []string{fmt.Sprintf("%s:%s", tag, level), "*:S"}
	}
	if tag != "" {
		return []string{fmt.Sprintf("%s:*", tag), "*:S"}
	}
	if level != "" {
		return []string{fmt.Sprintf("*:%s", level)}
	}
	return nil
}

// jwtRe catches bare JWTs wherever they appear (URLs, JSON bodies, custom headers).
var jwtRe = regexp.MustCompile(`eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]*`)

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)((?:proxy-)?authorization\s*[:=]\s*(?:bearer|basic|token)\s+)[^\s"']+`),
	regexp.MustCompile(`(?i)((?:access|refresh|id|auth|api)[_-]?(?:token|key)["']?\s*[:=]\s*["']?)[^\s"',&}]+`),
	regexp.MustCompile(`(?i)(password["']?\s*[:=]\s*["']?)[^\s"',&}]+`),
}

// redactSecrets masks credentials that commonly leak into debug logs
// (e.g. OkHttp header logging). Disable with --raw.
func redactSecrets(line string) string {
	for _, re := range secretPatterns {
		line = re.ReplaceAllString(line, "${1}***")
	}
	return jwtRe.ReplaceAllString(line, "***")
}

func pidOf(adb, serial, pkg string) string {
	r, err := exec.Run([]string{adb, "-s", serial, "shell", "pidof", pkg}, exec.WithTimeout(5000))
	if err != nil || r.ReturnCode != 0 {
		return ""
	}
	fields := strings.Fields(r.Stdout)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

// waitForPid blocks until the package has a running process or ctx is done.
func waitForPid(ctx context.Context, adb, serial, pkg string) string {
	for ctx.Err() == nil {
		if pid := pidOf(adb, serial, pkg); pid != "" {
			return pid
		}
		select {
		case <-ctx.Done():
		case <-time.After(time.Second):
		}
	}
	return ""
}

// streamLogs follows the app's logcat across process restarts: the stream is
// bound to a PID, so when the app is restarted (or dies and is relaunched) it
// reattaches to the new process instead of going silent.
func streamLogs(serial, adb, pkg string, filterArgs []string, redact bool) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dim := color.New(color.Faint)
	pid := pidOf(adb, serial, pkg)
	if pid == "" {
		dim.Printf("%s is not running — waiting for it to start (Ctrl+C to stop)...\n", pkg)
		if pid = waitForPid(ctx, adb, serial, pkg); pid == "" {
			return nil
		}
	}

	for ctx.Err() == nil {
		fmt.Printf("%s%s\n\n", color.New(color.Bold, color.FgGreen).Sprintf("Streaming logs for %s", pkg), dim.Sprintf(" (PID: %s) — Ctrl+C to stop", pid))

		runCtx, cancelRun := context.WithCancel(ctx)
		changed := make(chan struct{}, 1)
		go func(current string) {
			for {
				select {
				case <-runCtx.Done():
					return
				case <-time.After(time.Second):
				}
				if pidOf(adb, serial, pkg) != current {
					changed <- struct{}{}
					cancelRun()
					return
				}
			}
		}(pid)

		logcatArgs := append([]string{"-s", serial, "logcat", "-v", "threadtime", "--pid=" + pid}, filterArgs...)
		child := goexec.CommandContext(runCtx, adb, logcatArgs...)
		child.Stderr = os.Stderr
		stdout, err := child.StdoutPipe()
		if err != nil {
			cancelRun()
			return err
		}
		if err := child.Start(); err != nil {
			cancelRun()
			return err
		}

		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024) // very long lines must not end the stream
		lastLevel := "D"
		for scanner.Scan() {
			line := scanner.Text()
			if redact {
				line = redactSecrets(line)
			}
			formatted, lvl := formatLogLine(line, lastLevel)
			lastLevel = lvl
			fmt.Println(formatted)
		}
		_ = child.Wait()
		cancelRun()

		if ctx.Err() != nil {
			return nil
		}
		select {
		case <-changed:
		default:
			return cliErrors.NewCliError("adb logcat ended unexpectedly (device disconnected?).")
		}

		fmt.Println()
		if next := pidOf(adb, serial, pkg); next != "" {
			dim.Printf("%s restarted — reattaching.\n", pkg)
			pid = next
			continue
		}
		dim.Printf("%s exited — waiting for it to start again (Ctrl+C to stop)...\n", pkg)
		if pid = waitForPid(ctx, adb, serial, pkg); pid == "" {
			return nil
		}
	}
	return nil
}

func newLogCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "log [package]",
		Short: "Stream logcat for an app. Default: foreground app. Use --crash for crash logs.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			levelFlag, _ := cmd.Flags().GetString("level")
			tagFlag, _ := cmd.Flags().GetString("tag")
			serialFlag, _ := cmd.Flags().GetString("serial")
			crashFlag, _ := cmd.Flags().GetBool("crash")
			rawFlag, _ := cmd.Flags().GetBool("raw")

			if levelFlag != "" {
				upper := strings.ToUpper(levelFlag)
				valid := false
				for _, l := range validLevels {
					if l == upper {
						valid = true
						break
					}
				}
				if !valid {
					return cliErrors.NewCliError("Invalid log level '%s'. Valid levels: %s", levelFlag, strings.Join(validLevels, ", "))
				}
			}

			serial, err := device.ResolveSerialSingle(serialFlag)
			if err != nil {
				return err
			}

			if crashFlag {
				adb, err := sdk.GetAdbBin()
				if err != nil {
					return err
				}
				result, err := exec.Run([]string{adb, "-s", serial, "logcat", "-b", "crash", "-d"}, exec.WithTimeout(15000))
				if err != nil {
					return err
				}
				output := strings.TrimSpace(result.Stdout)
				if output == "" {
					color.New(color.Faint).Println("No crash logs found.")
					return nil
				}
				color.New(color.Bold, color.FgRed).Println("Crash logs:")
				fmt.Println()
				lastLevel := "E"
				for _, line := range strings.Split(output, "\n") {
					if !rawFlag {
						line = redactSecrets(line)
					}
					formatted, lvl := formatLogLine(line, lastLevel)
					lastLevel = lvl
					fmt.Println(formatted)
				}
				return nil
			}

			var pkg string
			if len(args) > 0 {
				pkg = args[0]
			}
			resolvedPkg, err := app.ResolvePackage(serial, pkg, true)
			if err != nil {
				return err
			}

			adb, err := sdk.GetAdbBin()
			if err != nil {
				return err
			}
			if !app.PackageInstalled(serial, resolvedPkg) {
				return cliErrors.NewCliError("Package '%s' is not installed on %s.", resolvedPkg, serial)
			}

			filterArgs := buildFilterArgs(levelFlag, tagFlag)
			return streamLogs(serial, adb, resolvedPkg, filterArgs, !rawFlag)
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	cmd.Flags().StringP("level", "l", "", "Minimum log level: V, D, I, W, E, F")
	cmd.Flags().StringP("tag", "t", "", "Filter by logcat tag")
	cmd.Flags().Bool("crash", false, "Dump last crash logs and exit")
	cmd.Flags().Bool("raw", false, "Do not mask credentials (Authorization headers, tokens) in the output")
	cmd.ValidArgsFunction = app.CompletePackages
	return cmd
}
