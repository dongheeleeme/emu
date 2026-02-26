//go:build windows

package exec

import (
	"fmt"
	goexec "os/exec"
	"syscall"
)

func SpawnDetached(cmd string, args []string) error {
	c := goexec.Command(cmd, args...)
	c.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x00000008, // DETACHED_PROCESS
	}
	c.Stdin = nil
	c.Stdout = nil
	c.Stderr = nil
	if err := c.Start(); err != nil {
		return fmt.Errorf("failed to spawn %s: %w", cmd, err)
	}
	go func() { _ = c.Wait() }()
	return nil
}
