package sdk

import (
	"runtime"
	"testing"
)

func TestGetHostAbi(t *testing.T) {
	abi := GetHostAbi()
	switch runtime.GOARCH {
	case "arm64":
		if abi != "arm64-v8a" {
			t.Errorf("expected arm64-v8a on arm64, got %s", abi)
		}
	default:
		if abi != "x86_64" {
			t.Errorf("expected x86_64 on %s, got %s", runtime.GOARCH, abi)
		}
	}
}

func TestGetAndroidHome(t *testing.T) {
	// This test depends on the environment; just verify it doesn't panic
	_, _ = GetAndroidHome()
}
