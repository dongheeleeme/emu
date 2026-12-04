package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDoctorExitCodeReflectsFailures(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	if err := os.Remove(filepath.Join(sb.home, "platform-tools", "adb")); err != nil {
		t.Fatal(err)
	}

	sb.run("doctor").mustFail(t, "Platform tools (adb)", "not found")
}

func TestDoctorFlagsOutdatedCmdlineTools(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	props := filepath.Join(sb.home, "cmdline-tools", "latest", "source.properties")
	if err := os.WriteFile(props, []byte("Pkg.Revision=7.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	sb.run("doctor").has(t, "outdated (v7.0)")
}

func TestMissingSdkIsReported(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	if err := os.RemoveAll(sb.home); err != nil {
		t.Fatal(err)
	}
	sb.run("list").mustFail(t, "ANDROID_HOME not found")
}

func TestDynamicShellCompletion(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "Pixel_9", "Tab_A")
	sb.addDevice("emulator-5554", "Pixel_9")
	sb.setPackages(pkgA, "com.other")

	sb.run("__complete", "start", "").mustSucceed(t).has(t, "Pixel_9", "Tab_A")
	sb.run("__complete", "stop", "").mustSucceed(t).has(t, "emulator-5554", "Pixel_9").lacks(t, "Tab_A")
	sb.run("__complete", "app", "kill", "").mustSucceed(t).has(t, pkgA, "com.other")
	sb.run("__complete", "screenshot", "--serial", "").mustSucceed(t).has(t, "emulator-5554")

	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		if out := sb.run("completion", shell).mustSucceed(t).out; !strings.Contains(out, "emu") {
			t.Errorf("%s completion script looks empty", shell)
		}
	}
}

func TestUnknownCommandAndFlagExitNonZero(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	sb.run("bogus").mustFail(t, "unknown command")
	sb.run("list", "--bogus").mustFail(t, "unknown flag")
}
