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

func TestParseForegroundApp(t *testing.T) {
	// API 28 style: mFocusedApp appears (earlier) in a different shape than mCurrentFocus.
	api28 := `    mFocusedApp=Token{7c3d752 ActivityRecord{9a5dfdd u0 org.chromium.webview_shell/.WebViewBrowserActivity t61}}
  mCurrentFocus=Window{c8d3cff u0 org.chromium.webview_shell/org.chromium.webview_shell.WebViewBrowserActivity}
  mFocusedApp=AppWindowToken{569da23 token=Token{7c3d752 ActivityRecord{9a5dfdd u0 org.chromium.webview_shell/.WebViewBrowserActivity t61}}}`
	api35 := `  mCurrentFocus=Window{24244cc u0 com.example.app/com.example.app.MainActivity}
  mFocusedApp=ActivityRecord{f014156 u0 com.example.app/com.example.app.MainActivity t17}`
	overlayFocus := `  mCurrentFocus=Window{1a2b u0 NotificationShade}
  mFocusedApp=ActivityRecord{f014156 u0 com.example.app/.MainActivity t17}`
	nullFocus := "  mCurrentFocus=null\n  mFocusedApp=null\n"

	tests := []struct {
		name, dump, pkg, activity string
	}{
		{"api28 prefers mCurrentFocus", api28, "org.chromium.webview_shell", "org.chromium.webview_shell.WebViewBrowserActivity"},
		{"api35", api35, "com.example.app", "com.example.app.MainActivity"},
		{"overlay falls back to mFocusedApp", overlayFocus, "com.example.app", ".MainActivity"},
		{"nested class", "mCurrentFocus=Window{1 u0 a.b/a.b.Outer$Inner}", "a.b", "a.b.Outer$Inner"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseForegroundApp(tt.dump)
			if got == nil {
				t.Fatal("expected app, got nil")
			}
			if got.Package != tt.pkg || got.Activity != tt.activity {
				t.Errorf("got %s/%s, want %s/%s", got.Package, got.Activity, tt.pkg, tt.activity)
			}
		})
	}
	if got := parseForegroundApp(nullFocus); got != nil {
		t.Errorf("expected nil for null focus, got %+v", got)
	}
	if got := parseForegroundApp(""); got != nil {
		t.Errorf("expected nil for empty dump, got %+v", got)
	}
}

func TestCleanMonkeyError(t *testing.T) {
	noisy := "args: [-p, com.x, -c, android.intent.category.LAUNCHER, 1]\n arg: \"-p\"\n** No activities found to run, monkey aborted.\n"
	if got := cleanMonkeyError(noisy); got != "No activities found to run, monkey aborted." {
		t.Errorf("got %q", got)
	}
	if got := cleanMonkeyError("garbage"); got != "no launchable activity found" {
		t.Errorf("got %q", got)
	}
}

func TestDescribeTargets(t *testing.T) {
	same := map[string]string{"a": "com.x", "b": "com.x"}
	if got := DescribeTargets([]string{"a"}, same, "on"); got != "'com.x'" {
		t.Errorf("single: %q", got)
	}
	if got := DescribeTargets([]string{"a", "b"}, same, "on"); got != "'com.x' on 2 device(s)" {
		t.Errorf("same pkg: %q", got)
	}
	diff := map[string]string{"a": "com.x", "b": "com.y"}
	if got := DescribeTargets([]string{"a", "b"}, diff, "on"); got != "'com.x' (a), 'com.y' (b)" {
		t.Errorf("different pkgs: %q", got)
	}
}
