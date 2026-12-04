package cmd

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestHostAbiMapping(t *testing.T) {
	// Replicate the logic: arm64 → arm64-v8a, else x86_64
	cases := []struct {
		arch string
		want string
	}{
		{"arm64", "arm64-v8a"},
		{"amd64", "x86_64"},
		{"386", "x86_64"},
	}
	for _, tc := range cases {
		t.Run(tc.arch, func(t *testing.T) {
			got := "x86_64"
			if tc.arch == "arm64" {
				got = "arm64-v8a"
			}
			if got != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestSystemImagePathParsing(t *testing.T) {
	re := regexp.MustCompile(`^system-images;android-(\d+);([^;]+);(.+)$`)

	tests := []struct {
		path    string
		match   bool
		api     string
		variant string
		abi     string
	}{
		{"system-images;android-35;google_apis;arm64-v8a", true, "35", "google_apis", "arm64-v8a"},
		{"system-images;android-34;google_apis_playstore;x86_64", true, "34", "google_apis_playstore", "x86_64"},
		{"system-images;android-33;default;x86_64", true, "33", "default", "x86_64"},
		{"invalid-path", false, "", "", ""},
		{"system-images;android-XX;default;x86_64", false, "", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			m := re.FindStringSubmatch(tt.path)
			if tt.match {
				if m == nil {
					t.Fatal("expected match")
				}
				if m[1] != tt.api || m[2] != tt.variant || m[3] != tt.abi {
					t.Errorf("got api=%s variant=%s abi=%s", m[1], m[2], m[3])
				}
			} else if m != nil {
				t.Error("expected no match")
			}
		})
	}
}

func TestAvdNameSanitization(t *testing.T) {
	sanitizeRe := regexp.MustCompile(`[^a-zA-Z0-9._-]`)
	sanitize := func(device string, apiLevel int) string {
		return sanitizeRe.ReplaceAllString(fmt.Sprintf("%s_API_%d", device, apiLevel), "_")
	}

	tests := []struct {
		device   string
		apiLevel int
		want     string
	}{
		{"pixel 9", 35, "pixel_9_API_35"},
		{"Pixel_9", 35, "Pixel_9_API_35"},
		{"my device (2024)", 34, "my_device__2024__API_34"},
	}

	for _, tt := range tests {
		t.Run(tt.device, func(t *testing.T) {
			got := sanitize(tt.device, tt.apiLevel)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDeviceProfileSorting(t *testing.T) {
	pixelRe := regexp.MustCompile(`(?i)^pixel`)
	pixelNumRe := regexp.MustCompile(`(?i)pixel_?(\d+)`)

	sortProfiles := func(devices []string) []string {
		var pixelDevices, otherDevices []string
		for _, d := range devices {
			if pixelRe.MatchString(d) {
				pixelDevices = append(pixelDevices, d)
			} else {
				otherDevices = append(otherDevices, d)
			}
		}
		sort.Slice(pixelDevices, func(i, j int) bool {
			mi := pixelNumRe.FindStringSubmatch(pixelDevices[i])
			mj := pixelNumRe.FindStringSubmatch(pixelDevices[j])
			ni, nj := 0, 0
			if mi != nil {
				fmt.Sscanf(mi[1], "%d", &ni)
			}
			if mj != nil {
				fmt.Sscanf(mj[1], "%d", &nj)
			}
			return ni > nj
		})
		sort.Strings(otherDevices)
		return append(pixelDevices, otherDevices...)
	}

	t.Run("pixel first, descending", func(t *testing.T) {
		result := sortProfiles([]string{"Nexus 5", "pixel_3", "pixel_9", "pixel_7", "Galaxy Nexus"})
		want := []string{"pixel_9", "pixel_7", "pixel_3", "Galaxy Nexus", "Nexus 5"}
		for i, v := range result {
			if v != want[i] {
				t.Errorf("index %d: got %q, want %q", i, v, want[i])
			}
		}
	})

	t.Run("other devices alphabetical", func(t *testing.T) {
		result := sortProfiles([]string{"Zebra", "Alpha", "Medium"})
		want := []string{"Alpha", "Medium", "Zebra"}
		for i, v := range result {
			if v != want[i] {
				t.Errorf("index %d: got %q, want %q", i, v, want[i])
			}
		}
	})

	t.Run("empty list", func(t *testing.T) {
		result := sortProfiles([]string{})
		if len(result) != 0 {
			t.Errorf("expected empty, got %v", result)
		}
	})
}

func TestCleanAvdManagerOutput(t *testing.T) {
	in := "Loading local repository...   [=========    ] 25%\nFetch remote repository...\nWarning: unexpected element (uri:\"\", local:\"abis\")\nError: No device found matching --device pixel_6.\nnull\n"
	if got := cleanAvdManagerOutput(in); got != "Error: No device found matching --device pixel_6." {
		t.Errorf("got %q", got)
	}
	if got := cleanAvdManagerOutput("\n\n"); got != "(no details from avdmanager)" {
		t.Errorf("empty: %q", got)
	}
}

func TestSuggestProfiles(t *testing.T) {
	profiles := []string{"pixel_9", "pixel_8_pro", "Nexus 5", "pixel_tablet"}
	if got := suggestProfiles(profiles, "Pixel9"); !strings.Contains(got, "pixel_9") {
		t.Errorf("expected pixel_9 suggestion, got %q", got)
	}
	if got := suggestProfiles(profiles, "zzz"); !strings.Contains(got, "Examples:") {
		t.Errorf("expected examples fallback, got %q", got)
	}
}
