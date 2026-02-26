package exec

import (
	"bytes"
	"context"
	"errors"
	"os"
	goexec "os/exec"
	"strings"
	"syscall"
	"time"

	cliErrors "github.com/stringdong/emu/internal/errors"
)

type RunResult struct {
	Stdout     string
	Stderr     string
	ReturnCode int
}

type RunOptions struct {
	Capture   bool
	TimeoutMs int
}

func defaultRunOptions() RunOptions {
	return RunOptions{Capture: true, TimeoutMs: 10000}
}

func Run(cmd []string, opts ...func(*RunOptions)) (RunResult, error) {
	o := defaultRunOptions()
	for _, fn := range opts {
		fn(&o)
	}
	return runCmd(cmd, "", o)
}

func RunWithStdin(cmd []string, stdin string, opts ...func(*RunOptions)) (RunResult, error) {
	o := RunOptions{Capture: true, TimeoutMs: 30000}
	for _, fn := range opts {
		fn(&o)
	}
	return runCmd(cmd, stdin, o)
}

func WithTimeout(ms int) func(*RunOptions) {
	return func(o *RunOptions) {
		o.TimeoutMs = ms
	}
}

func WithInheritStdio() func(*RunOptions) {
	return func(o *RunOptions) {
		o.Capture = false
	}
}

func runCmd(cmd []string, stdin string, opts RunOptions) (RunResult, error) {
	if len(cmd) == 0 {
		return RunResult{}, cliErrors.NewCliError("empty command")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(opts.TimeoutMs)*time.Millisecond)
	defer cancel()

	c := goexec.CommandContext(ctx, cmd[0], cmd[1:]...)

	var stdoutBuf, stderrBuf bytes.Buffer

	if opts.Capture {
		c.Stdout = &stdoutBuf
		c.Stderr = &stderrBuf
	} else {
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
	}

	if stdin != "" {
		c.Stdin = strings.NewReader(stdin)
	}

	err := c.Run()

	exitCode := 0
	if c.ProcessState != nil {
		exitCode = c.ProcessState.ExitCode()
	}

	result := RunResult{
		Stdout:     stdoutBuf.String(),
		Stderr:     stderrBuf.String(),
		ReturnCode: exitCode,
	}

	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return result, cliErrors.NewCliError("Command timed out: %s", strings.Join(cmd, " "))
		}
		if errors.Is(err, goexec.ErrNotFound) {
			return result, cliErrors.NewCliError("Command not found: %s", cmd[0])
		}
		var pathErr *os.PathError
		if errors.As(err, &pathErr) && errors.Is(pathErr.Err, syscall.ENOENT) {
			return result, cliErrors.NewCliError("Command not found: %s", cmd[0])
		}
		// Non-zero exit is not an error — caller checks ReturnCode
		var exitErr *goexec.ExitError
		if errors.As(err, &exitErr) {
			result.ReturnCode = exitErr.ExitCode()
			return result, nil
		}
		return result, cliErrors.NewCliError("Command failed: %s", err)
	}

	return result, nil
}

// SpawnDetached is implemented in spawn_unix.go and spawn_windows.go
