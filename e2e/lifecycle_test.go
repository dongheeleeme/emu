package e2e

import (
	"strings"
	"testing"
)

func TestList(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "Pixel_9", "Tab_A")
	sb.addDevice("emulator-5554", "Pixel_9")

	sb.run("list").mustSucceed(t).has(t, "Pixel_9", "Tab_A", "+ Running", "- Stopped", "emulator-5554", "2 AVD(s), 1 running")
}

func TestStartWaitsForBootCompletion(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "Pixel_9")

	sb.run("start", "Pixel_9").mustSucceed(t).has(t, "is ready on emulator-5554")

	// The fake reports "not booted" twice, so success must have taken >= 3 polls.
	if n := sb.adbCalls("getprop sys.boot_completed"); n < 3 {
		t.Errorf("start returned after %d boot polls; it must wait for sys.boot_completed", n)
	}
	if got := sb.emulatorLaunches(); len(got) != 1 || got[0] != "Pixel_9" {
		t.Errorf("unexpected launches: %v", got)
	}
}

func TestStartNoWaitReturnsBeforeBoot(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "Pixel_9")

	sb.run("start", "--no-wait", "Pixel_9").mustSucceed(t).has(t, "launched (not waiting for boot)")
	if n := sb.adbCalls("getprop sys.boot_completed"); n != 0 {
		t.Errorf("--no-wait must not poll boot state, saw %d polls", n)
	}
}

func TestStartIsCaseInsensitiveAndRejectsUnknown(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "Pixel_9", "Tab_A")

	sb.run("start", "--no-wait", "pixel_9").mustSucceed(t)
	if got := sb.emulatorLaunches(); len(got) != 1 || got[0] != "Pixel_9" {
		t.Errorf("case-insensitive match should launch canonical name, got %v", got)
	}

	r := sb.run("start", "nope").mustFail(t, "AVD 'nope' not found", "Available: Pixel_9, Tab_A")
	if r.code != 1 {
		t.Errorf("exit code = %d, want 1", r.code)
	}
}

func TestStartAlreadyRunningDoesNotRelaunch(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "Pixel_9")
	sb.addDevice("emulator-5554", "Pixel_9")

	sb.run("start", "Pixel_9").mustSucceed(t).has(t, "already running on emulator-5554")
	if got := sb.emulatorLaunches(); len(got) != 0 {
		t.Errorf("must not launch a second instance, got %v", got)
	}
}

func TestStartMultipleAvdsLaunchesAllBeforeWaiting(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A", "B")

	r := sb.run("start", "A", "B").mustSucceed(t)
	r.has(t, "'A' is ready", "'B' is ready")
	if got := sb.emulatorLaunches(); len(got) != 2 {
		t.Errorf("expected both AVDs launched, got %v", got)
	}
	// Both "Starting" lines must precede the first "ready" line (parallel boot).
	if strings.Index(r.out, "Starting 'B'") > strings.Index(r.out, "is ready") {
		t.Errorf("second AVD was launched only after the first finished booting:\n%s", r.out)
	}
}

func TestStartReportsEmulatorCrash(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "crashy")

	r := sb.run("start", "crashy").mustFail(t, "exited before it came up", "FATAL | Broken AVD system path", "Full log:")
	r.lacks(t, "is ready", "still booting")
}

func TestStopWaitsForShutdown(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "Pixel_9")
	sb.addDevice("emulator-5554", "Pixel_9")

	sb.run("stop", "Pixel_9").mustSucceed(t).has(t, "emulator-5554 stopped")
	// The fake keeps listing the device for two more `adb devices` calls.
	if sb.exists("dev_emulator-5554") {
		t.Error("stop reported success while the device was still listed by adb")
	}
}

func TestStopBySerialAndUnknownTarget(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "Pixel_9")
	sb.addDevice("emulator-5554", "Pixel_9")

	sb.run("stop", "nope").mustFail(t, "No running emulator matching 'nope'")
	if !sb.exists("dev_emulator-5554") {
		t.Fatal("a non-matching stop must not touch running emulators")
	}
	sb.run("stop", "emulator-5554").mustSucceed(t)
}

func TestStopWithNothingRunningIsNotAnError(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "Pixel_9")
	sb.run("stop", "--all").mustSucceed(t).has(t, "No running emulators found")
}

func TestStopAllFailureYieldsNonZeroExit(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A", "B")
	sb.addDevice("emulator-5554", "A")
	sb.addDevice("emulator-5556", "B")
	sb.write("failkill_emulator-5556", "")

	sb.run("stop", "--all").mustFail(t, "1 succeeded, 1 failed", "Failed to stop emulator-5556")
	if sb.exists("dev_emulator-5554") {
		t.Error("the healthy emulator should still have been stopped")
	}
}

func TestRestartBySerialRestartsTheRightAvd(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A", "B")
	sb.addDevice("emulator-5554", "A")
	sb.addDevice("emulator-5556", "B")

	// Regression: restart <serial> used to treat the serial as an AVD name.
	sb.run("restart", "emulator-5556").mustSucceed(t).has(t, "Stopping emulator-5556", "'B' is ready")
	if got := sb.emulatorLaunches(); len(got) != 1 || got[0] != "B" {
		t.Errorf("expected only B relaunched, got %v", got)
	}
	if !sb.exists("dev_emulator-5554") {
		t.Error("restart must not touch other emulators")
	}
}

func TestRestartNotRunningFails(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	sb.run("restart", "A").mustFail(t, "No running emulators found")
}

func TestColdBootPassesNoSnapshotLoad(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	sb.addDevice("emulator-5554", "A")

	sb.run("cold", "A").mustSucceed(t)
	if got := sb.emulatorLaunches(); len(got) != 1 || got[0] != "A -no-snapshot-load" {
		t.Errorf("launches = %v", got)
	}
}

func TestWipeRequiresConfirmation(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")

	// Without a terminal and without --yes, data must never be erased.
	sb.run("wipe", "A").mustFail(t, "not running in a terminal")
	if got := sb.emulatorLaunches(); len(got) != 0 {
		t.Fatalf("wipe launched the emulator without confirmation: %v", got)
	}

	sb.run("wipe", "A", "--yes").mustSucceed(t)
	if got := sb.emulatorLaunches(); len(got) != 1 || got[0] != "A -wipe-data" {
		t.Errorf("launches = %v", got)
	}
}

func TestDeleteRequiresConfirmationAndStopsRunningAvd(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A", "B")
	sb.addDevice("emulator-5554", "A")

	sb.run("delete", "A").mustFail(t, "not running in a terminal")
	if strings.Contains(sb.read("avdmanager.log"), "delete") {
		t.Fatal("delete ran without confirmation")
	}

	sb.run("delete", "A", "-y").mustSucceed(t).has(t, "stopping first", "'A' deleted")
	if sb.exists("dev_emulator-5554") {
		t.Error("running AVD should be stopped before deletion")
	}
	if strings.Contains(sb.read("avds"), "A\n") {
		t.Errorf("AVD still listed: %q", sb.read("avds"))
	}
}
