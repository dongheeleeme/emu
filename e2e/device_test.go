package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	pkgA = "com.example.app"
	// API 28 only exposes the focus fields in the plain `dumpsys window` dump.
	fgAPI28 = "  mCurrentFocus=Window{c8d3cff u0 com.example.app/com.example.app.MainActivity}\n" +
		"  mFocusedApp=AppWindowToken{569da23 token=Token{7c3d752 ActivityRecord{9a5dfdd u0 com.example.app/.MainActivity t61}}}\n"
	fgAPI35 = "  mCurrentFocus=Window{24244cc u0 com.example.app/com.example.app.MainActivity}\n" +
		"  mFocusedApp=ActivityRecord{f014156 u0 com.example.app/com.example.app.MainActivity t17}\n"
)

func TestAppCurrentDetectsForeground(t *testing.T) {
	t.Parallel()
	for name, dump := range map[string]string{"api28": fgAPI28, "api35": fgAPI35} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sb := newSandbox(t, "A")
			sb.addDevice("emulator-5554", "A")
			sb.setForeground("emulator-5554", dump)

			sb.run("app", "current").mustSucceed(t).has(t, "Package:", pkgA, "com.example.app.MainActivity")
		})
	}
}

func TestAppKillAutoDetectsForegroundApp(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	sb.addDevice("emulator-5554", "A")
	sb.setPackages(pkgA)
	sb.setForeground("emulator-5554", fgAPI28)

	sb.run("app", "kill").mustSucceed(t).has(t, "Auto-detected foreground app: "+pkgA, "Killed: "+pkgA)
	if sb.adbCalls("am force-stop "+pkgA) != 1 {
		t.Errorf("force-stop not issued exactly once:\n%s", sb.read("adb.log"))
	}
}

func TestAppKillAndStartRejectUninstalledPackage(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	sb.addDevice("emulator-5554", "A")
	sb.setPackages(pkgA)

	for _, sub := range []string{"kill", "start"} {
		sb.run("app", sub, "com.missing").mustFail(t, "Package 'com.missing' is not installed")
	}
	if sb.adbCalls("force-stop") != 0 {
		t.Error("must not force-stop a package that is not installed")
	}
}

func TestAppStartLaunchesResolvedActivity(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	sb.addDevice("emulator-5554", "A")
	sb.setPackages(pkgA)

	sb.run("app", "start", pkgA).mustSucceed(t).has(t, "Started: "+pkgA)
	if sb.adbCalls("am start -n "+pkgA+"/.MainActivity") != 1 {
		t.Errorf("activity not started:\n%s", sb.read("adb.log"))
	}
}

func TestAppClearRequiresConfirmation(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	sb.addDevice("emulator-5554", "A")
	sb.setPackages(pkgA)

	sb.run("app", "clear", pkgA).mustFail(t, "not running in a terminal")
	if sb.adbCalls("pm clear") != 0 {
		t.Fatal("app data cleared without confirmation")
	}
}

func TestSerialFlagSelectsDevice(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A", "B")
	sb.addDevice("emulator-5554", "A")
	sb.addDevice("emulator-5556", "B")
	sb.setPackages(pkgA)

	sb.run("app", "kill", pkgA, "-s", "emulator-5556").mustSucceed(t)
	if sb.adbCalls("-s emulator-5556 shell am force-stop") != 1 || sb.adbCalls("-s emulator-5554 shell am force-stop") != 0 {
		t.Errorf("wrong device targeted:\n%s", sb.read("adb.log"))
	}
}

func TestMultipleDevicesWithoutTerminalFailsCleanly(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A", "B")
	sb.addDevice("emulator-5554", "A")
	sb.addDevice("emulator-5556", "B")

	// Regression: this used to print raw escape codes and "Unexpected error: EOF".
	sb.run("app", "current").mustFail(t, "not running in a terminal", "--serial").lacks(t, "EOF", "Unexpected error", "\x1b")
}

func TestNoRunningEmulators(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	sb.run("app", "current").mustFail(t, "No running emulators found")
	sb.run("screenshot").mustFail(t, "No running emulators found")
}

func TestScreenshotWritesValidPng(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	sb.addDevice("emulator-5554", "A")
	out := filepath.Join(sb.state, "shot.png")

	sb.run("screenshot", "-o", out).mustSucceed(t).has(t, "Screenshot saved")
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "\x89PNG\r\n\x1a\n") {
		t.Errorf("not a PNG: %q", data)
	}
	if sb.adbCalls("exec-out screencap") != 1 || sb.adbCalls(" pull ") != 0 {
		t.Errorf("screenshot should be a single exec-out call:\n%s", sb.read("adb.log"))
	}
}

func TestInstall(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	sb.addDevice("emulator-5554", "A")
	good, bad := filepath.Join(sb.state, "app.apk"), filepath.Join(sb.state, "bad.apk")
	for _, p := range []string{good, bad} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	sb.run("install", good).mustSucceed(t).has(t, "Successfully installed app.apk")
	sb.run("install", bad).mustFail(t, "Installation failed", "INSTALL_PARSE_FAILED_NOT_APK")
	sb.run("install", filepath.Join(sb.state, "missing.apk")).mustFail(t, "APK not found")
}

func TestLogCrashRedactsSecrets(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	sb.addDevice("emulator-5554", "A")

	r := sb.run("log", "--crash").mustSucceed(t)
	r.has(t, "Authorization: Bearer ***", "FATAL EXCEPTION").lacks(t, "eyJ")

	sb.run("log", "--crash", "--raw").mustSucceed(t).has(t, "eyJhbGciOiJIUzI1NiJ9")
}

func TestLogRejectsInvalidLevel(t *testing.T) {
	t.Parallel()
	sb := newSandbox(t, "A")
	sb.run("log", "--level", "X").mustFail(t, "Invalid log level 'X'")
}
