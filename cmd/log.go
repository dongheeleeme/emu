package cmd

import (
	"bufio"
	"fmt"
	"os"
	goexec "os/exec"
	"os/signal"
	"regexp"
	"strings"
	"syscall"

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
			pidResult, err := exec.Run([]string{adb, "-s", serial, "shell", "pidof", resolvedPkg}, exec.WithTimeout(5000))
			if err != nil {
				return err
			}
			pid := strings.TrimSpace(pidResult.Stdout)
			if pidResult.ReturnCode != 0 || pid == "" {
				return cliErrors.NewCliError("App '%s' is not running. Start the app first with: emu app start %s", resolvedPkg, resolvedPkg)
			}

			filterArgs := buildFilterArgs(levelFlag, tagFlag)
			logcatArgs := []string{"-s", serial, "logcat", "-v", "threadtime", fmt.Sprintf("--pid=%s", pid)}
			logcatArgs = append(logcatArgs, filterArgs...)

			fmt.Printf("%s%s\n\n", color.New(color.Bold, color.FgGreen).Sprintf("Streaming logs for %s", resolvedPkg), color.New(color.Faint).Sprintf(" (PID: %s) — Ctrl+C to stop", pid))

			child := goexec.Command(adb, logcatArgs...)
			stdout, err := child.StdoutPipe()
			if err != nil {
				return err
			}
			child.Stderr = os.Stderr
			if err := child.Start(); err != nil {
				return err
			}

			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
			go func() {
				<-sigCh
				child.Process.Kill()
			}()

			scanner := bufio.NewScanner(stdout)
			lastLevel := "D"
			for scanner.Scan() {
				formatted, lvl := formatLogLine(scanner.Text(), lastLevel)
				lastLevel = lvl
				fmt.Println(formatted)
			}

			child.Wait()
			return nil
		},
	}
	cmd.Flags().StringP("serial", "s", "", "Target emulator serial")
	cmd.Flags().StringP("level", "l", "", "Minimum log level: V, D, I, W, E, F")
	cmd.Flags().StringP("tag", "t", "", "Filter by logcat tag")
	cmd.Flags().Bool("crash", false, "Dump last crash logs and exit")
	return cmd
}
