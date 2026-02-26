package app

import (
	"strings"
	"testing"
)

func TestIsSystemLauncher(t *testing.T) {
	launchers := []string{
		"com.android.launcher3",
		"com.google.android.apps.nexuslauncher",
		"com.android.systemui",
		"com.sec.android.app.launcher",
		"com.miui.home",
		"com.huawei.android.launcher",
		"com.oppo.launcher",
		"com.oneplus.launcher",
	}
	for _, pkg := range launchers {
		if !IsSystemLauncher(pkg) {
			t.Errorf("expected %q to be a system launcher", pkg)
		}
	}

	nonLaunchers := []string{
		"com.example.myapp",
		"com.google.android.youtube",
		"org.mozilla.firefox",
	}
	for _, pkg := range nonLaunchers {
		if IsSystemLauncher(pkg) {
			t.Errorf("expected %q to NOT be a system launcher", pkg)
		}
	}
}

func TestExtractAdbError(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains string
	}{
		{
			"security exception",
			`Exception occurred while executing 'grant':
java.lang.SecurityException: Package com.example has not requested permission android.permission.CAMERA
	at com.android.server.pm.permission.PermissionManagerServiceImpl.grantRuntimePermissionInternal(PermissionManagerServiceImpl.java:1423)
	at com.android.server.pm.permission.PermissionManagerServiceImpl.grantRuntimePermission(PermissionManagerServiceImpl.java:1337)`,
			"SecurityException: Package com.example has not requested permission android.permission.CAMERA",
		},
		{
			"illegal argument",
			`Exception occurred while executing 'grant':
java.lang.IllegalArgumentException: Unknown permission: android.permission.FOO
	at com.android.server.pm.PackageManagerShellCommand.runGrantRevokePermission(PackageManagerShellCommand.java:2672)`,
			"IllegalArgumentException: Unknown permission: android.permission.FOO",
		},
		{
			"simple error",
			"Error: Package not found",
			"Error: Package not found",
		},
		{
			"empty",
			"",
			"unknown error",
		},
		{
			"multiline no exception",
			"line1\nline2\nline3",
			"line1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractAdbError(tt.input)
			if !strings.Contains(got, tt.contains) {
				t.Errorf("extractAdbError() = %q, want it to contain %q", got, tt.contains)
			}
		})
	}
}
