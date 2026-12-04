package sdk

import (
	"os"
	"path/filepath"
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

func TestCmdlineToolsRevision(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "7.0", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "7.0", "source.properties"), []byte("Pkg.Desc=x\nPkg.Revision=7.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rev := CmdlineToolsRevision(filepath.Join(bin, "avdmanager"))
	if rev != "7.0" || MajorVersion(rev) != 7 {
		t.Errorf("rev=%q major=%d", rev, MajorVersion(rev))
	}
	if CmdlineToolsRevision(filepath.Join(dir, "missing", "bin", "avdmanager")) != "" {
		t.Error("expected empty revision when source.properties is absent")
	}
	if MajorVersion("12.0.1") != 12 || MajorVersion("x") != 0 {
		t.Error("MajorVersion parsing")
	}
}
