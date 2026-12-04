package e2e

import (
	"os"
	"testing"
)

// TestRealEmulatorSmoke drives a real emulator end to end. It is opt-in because
// it needs an Android SDK and takes minutes:
//
//	EMU_E2E_REAL=1 EMU_E2E_AVD=<avd name> go test ./e2e -run Real -v
func TestRealEmulatorSmoke(t *testing.T) {
	avd := os.Getenv("EMU_E2E_AVD")
	if os.Getenv("EMU_E2E_REAL") != "1" || avd == "" {
		t.Skip("set EMU_E2E_REAL=1 and EMU_E2E_AVD=<name> to run against a real emulator")
	}
	// Use the real SDK from the environment instead of the fake one.
	sb := &sandbox{t: t, home: os.Getenv("ANDROID_HOME"), state: t.TempDir()}
	if sb.home == "" {
		t.Skip("ANDROID_HOME not set")
	}
	t.Cleanup(func() { sb.run("stop", avd) }) // only the AVD under test

	sb.run("start", avd).mustSucceed(t).has(t, "is ready on")
	sb.run("list").mustSucceed(t).has(t, avd, "+ Running")
	sb.run("app", "current").mustSucceed(t)
	sb.run("screenshot", "-o", sb.state+"/shot.png").mustSucceed(t)
	sb.run("restart", avd).mustSucceed(t).has(t, "is ready on")
	sb.run("stop", avd).mustSucceed(t).has(t, "stopped")
}
