// Package e2e runs the real emu binary against a fake Android SDK (see
// fakesdk_test.go), so critical user paths are verified without an emulator.
package e2e

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

var emuBin string

func TestMain(m *testing.M) {
	if runtime.GOOS == "windows" {
		os.Exit(0) // the fake SDK is made of POSIX shell scripts
	}
	dir, err := os.MkdirTemp("", "emu-e2e-bin")
	if err != nil {
		panic(err)
	}
	emuBin = filepath.Join(dir, "emu")
	build := exec.Command("go", "build", "-o", emuBin, "..")
	if out, err := build.CombinedOutput(); err != nil {
		os.RemoveAll(dir)
		panic("building emu failed: " + err.Error() + "\n" + string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type sandbox struct {
	t     *testing.T
	home  string // fake ANDROID_HOME
	state string
}

func writeScript(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// newSandbox creates an isolated fake SDK with the given AVDs defined.
func newSandbox(t *testing.T, avds ...string) *sandbox {
	t.Helper()
	root := t.TempDir()
	sb := &sandbox{t: t, home: filepath.Join(root, "sdk"), state: filepath.Join(root, "state")}
	if err := os.MkdirAll(sb.state, 0o755); err != nil {
		t.Fatal(err)
	}
	writeScript(t, filepath.Join(sb.home, "platform-tools", "adb"), fakeAdb)
	writeScript(t, filepath.Join(sb.home, "emulator", "emulator"), fakeEmulator)
	writeScript(t, filepath.Join(sb.home, "cmdline-tools", "latest", "bin", "avdmanager"), fakeAvdManager)
	writeScript(t, filepath.Join(sb.home, "cmdline-tools", "latest", "bin", "sdkmanager"), "#!/bin/sh\nexit 0\n")
	sb.write("avds", strings.Join(avds, "\n")+"\n")
	sb.write("adb.log", "")
	sb.write("emulator.log", "")
	// When a test ends (or fails) the state dir disappears, which also ends
	// any fake emulator process still polling for its dev_ file.
	t.Cleanup(func() { os.RemoveAll(sb.state) })
	return sb
}

func (sb *sandbox) write(name, content string) {
	sb.t.Helper()
	if err := os.WriteFile(filepath.Join(sb.state, name), []byte(content), 0o644); err != nil {
		sb.t.Fatal(err)
	}
}

func (sb *sandbox) read(name string) string {
	b, _ := os.ReadFile(filepath.Join(sb.state, name))
	return string(b)
}

func (sb *sandbox) exists(name string) bool {
	_, err := os.Stat(filepath.Join(sb.state, name))
	return err == nil
}

// addDevice seeds an already-running emulator (booted, unless bootPolls > 0).
// A background goroutine is not needed: the fake emulator process is only
// started by emu itself.
func (sb *sandbox) addDevice(serial, avd string) {
	sb.write("dev_"+serial, "device")
	sb.write("avd_"+serial, avd+"\n")
}

func (sb *sandbox) setPackages(pkgs ...string) { sb.write("packages", strings.Join(pkgs, "\n")+"\n") }

func (sb *sandbox) setForeground(serial, dump string) { sb.write("fg_"+serial, dump) }

func (sb *sandbox) emulatorLaunches() []string {
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(sb.read("emulator.log")), "\n") {
		if l != "" {
			out = append(out, strings.TrimSpace(l))
		}
	}
	return out
}

func (sb *sandbox) adbCalls(substr string) int {
	return strings.Count(sb.read("adb.log"), substr)
}

type result struct {
	out  string // combined stdout+stderr
	code int
}

// run executes emu with stdin detached from any terminal.
func (sb *sandbox) run(args ...string) result {
	sb.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, emuBin, args...)
	cmd.Dir = sb.state
	cmd.Env = append(os.Environ(),
		"ANDROID_HOME="+sb.home, "ANDROID_SDK_ROOT="+sb.home,
		"HOME="+filepath.Dir(sb.home), "FAKE_STATE="+sb.state,
		"NO_COLOR=1",
	)
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		sb.t.Fatalf("running emu %v: %v", args, err)
	}
	if ctx.Err() != nil {
		sb.t.Fatalf("emu %v timed out\n%s", args, buf.String())
	}
	return result{out: buf.String(), code: code}
}

func (r result) mustSucceed(t *testing.T) result {
	t.Helper()
	if r.code != 0 {
		t.Fatalf("expected exit 0, got %d\n%s", r.code, r.out)
	}
	return r
}

func (r result) mustFail(t *testing.T, contains ...string) result {
	t.Helper()
	if r.code == 0 {
		t.Fatalf("expected non-zero exit\n%s", r.out)
	}
	for _, c := range contains {
		if !strings.Contains(r.out, c) {
			t.Errorf("output missing %q\n%s", c, r.out)
		}
	}
	return r
}

func (r result) has(t *testing.T, contains ...string) result {
	t.Helper()
	for _, c := range contains {
		if !strings.Contains(r.out, c) {
			t.Errorf("output missing %q\n%s", c, r.out)
		}
	}
	return r
}

func (r result) lacks(t *testing.T, contains ...string) result {
	t.Helper()
	for _, c := range contains {
		if strings.Contains(r.out, c) {
			t.Errorf("output unexpectedly contains %q\n%s", c, r.out)
		}
	}
	return r
}
