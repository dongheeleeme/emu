package sdk

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	cliErrors "github.com/stringdong/emu/internal/errors"
)

var (
	androidHomeOnce sync.Once
	androidHomeVal  string
	androidHomeErr  error

	emulatorBinOnce sync.Once
	emulatorBinVal  string
	emulatorBinErr  error

	adbBinOnce sync.Once
	adbBinVal  string
	adbBinErr  error

	avdManagerBinOnce sync.Once
	avdManagerBinVal  string
	avdManagerBinErr  error

	sdkManagerBinOnce sync.Once
	sdkManagerBinVal  string
	sdkManagerBinErr  error
)

func GetAndroidHome() (string, error) {
	androidHomeOnce.Do(func() {
		androidHomeVal, androidHomeErr = findAndroidHome()
	})
	return androidHomeVal, androidHomeErr
}

func findAndroidHome() (string, error) {
	for _, envKey := range []string{"ANDROID_HOME", "ANDROID_SDK_ROOT"} {
		if val := os.Getenv(envKey); val != "" {
			if info, err := os.Stat(val); err == nil && info.IsDir() {
				return val, nil
			}
		}
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", cliErrors.NewCliError("ANDROID_HOME not found.\nSet the ANDROID_HOME environment variable or install Android SDK.")
	}

	candidates := []string{
		filepath.Join(home, "Android", "Sdk"),
		filepath.Join(home, "Library", "Android", "sdk"),
	}
	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		candidates = append(candidates, filepath.Join(localAppData, "Android", "Sdk"))
	}

	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			return p, nil
		}
	}

	return "", cliErrors.NewCliError("ANDROID_HOME not found.\nSet the ANDROID_HOME environment variable or install Android SDK.")
}

func GetEmulatorBin() (string, error) {
	emulatorBinOnce.Do(func() {
		sdk, err := GetAndroidHome()
		if err != nil {
			emulatorBinErr = err
			return
		}
		names := []string{"emulator"}
		if runtime.GOOS == "windows" {
			names = append(names, "emulator.exe")
		}
		for _, name := range names {
			candidate := filepath.Join(sdk, "emulator", name)
			if _, err := os.Stat(candidate); err == nil {
				emulatorBinVal = candidate
				return
			}
		}
		emulatorBinErr = cliErrors.NewCliError("emulator binary not found in SDK.")
	})
	return emulatorBinVal, emulatorBinErr
}

func GetAdbBin() (string, error) {
	adbBinOnce.Do(func() {
		sdk, err := GetAndroidHome()
		if err != nil {
			adbBinErr = err
			return
		}
		names := []string{"adb"}
		if runtime.GOOS == "windows" {
			names = append(names, "adb.exe")
		}
		for _, name := range names {
			candidate := filepath.Join(sdk, "platform-tools", name)
			if _, err := os.Stat(candidate); err == nil {
				adbBinVal = candidate
				return
			}
		}
		adbBinErr = cliErrors.NewCliError("adb binary not found in SDK.")
	})
	return adbBinVal, adbBinErr
}

func getCmdlineToolsBinDirs() []string {
	sdk, err := GetAndroidHome()
	if err != nil {
		return nil
	}

	var dirs []string

	// 1. cmdline-tools/latest
	dirs = append(dirs, filepath.Join(sdk, "cmdline-tools", "latest", "bin"))

	// 2. cmdline-tools/{version} — highest version first
	cmdlineDir := filepath.Join(sdk, "cmdline-tools")
	if entries, err := os.ReadDir(cmdlineDir); err == nil {
		var versions []string
		for _, e := range entries {
			if e.IsDir() && e.Name() != "latest" {
				versions = append(versions, e.Name())
			}
		}
		sort.Slice(versions, func(i, j int) bool {
			ni, _ := strconv.ParseFloat(versions[i], 64)
			nj, _ := strconv.ParseFloat(versions[j], 64)
			return ni > nj
		})
		for _, v := range versions {
			dirs = append(dirs, filepath.Join(cmdlineDir, v, "bin"))
		}
	}

	// 3. Legacy tools/bin
	dirs = append(dirs, filepath.Join(sdk, "tools", "bin"))

	return dirs
}

func findCmdlineTool(names []string, notFoundMsg string) (string, error) {
	for _, binDir := range getCmdlineToolsBinDirs() {
		for _, name := range names {
			candidate := filepath.Join(binDir, name)
			if _, err := os.Stat(candidate); err == nil {
				return candidate, nil
			}
		}
	}
	return "", cliErrors.NewCliError("%s", notFoundMsg)
}

func GetAvdManagerBin() (string, error) {
	avdManagerBinOnce.Do(func() {
		names := []string{"avdmanager"}
		if runtime.GOOS == "windows" {
			names = append(names, "avdmanager.bat")
		}
		avdManagerBinVal, avdManagerBinErr = findCmdlineTool(names,
			"avdmanager not found in SDK.\n"+
				"Install Android SDK Command-line Tools:\n"+
				"  Android Studio → SDK Manager → SDK Tools → Android SDK Command-line Tools (latest)\n"+
				"  or: sdkmanager \"cmdline-tools;latest\"")
	})
	return avdManagerBinVal, avdManagerBinErr
}

func GetSdkManagerBin() (string, error) {
	sdkManagerBinOnce.Do(func() {
		names := []string{"sdkmanager"}
		if runtime.GOOS == "windows" {
			names = append(names, "sdkmanager.bat")
		}
		sdkManagerBinVal, sdkManagerBinErr = findCmdlineTool(names,
			"sdkmanager not found in SDK.\n"+
				"Install Android SDK Command-line Tools:\n"+
				"  Android Studio → SDK Manager → SDK Tools → Android SDK Command-line Tools (latest)")
	})
	return sdkManagerBinVal, sdkManagerBinErr
}

func GetHostAbi() string {
	if runtime.GOARCH == "arm64" {
		return "arm64-v8a"
	}
	return "x86_64"
}

// CmdlineToolsRevision returns the Pkg.Revision of the command-line tools that
// own binPath (<sdk>/cmdline-tools/<ver>/bin/<tool>), or "" when unknown
// (e.g. the legacy <sdk>/tools/bin layout has no such file).
func CmdlineToolsRevision(binPath string) string {
	props := filepath.Join(filepath.Dir(filepath.Dir(binPath)), "source.properties")
	data, err := os.ReadFile(props)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "Pkg.Revision="); ok {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// MajorVersion parses the leading integer of a revision such as "7.0" or "12.0.1".
func MajorVersion(rev string) int {
	major, _, _ := strings.Cut(rev, ".")
	n, err := strconv.Atoi(major)
	if err != nil {
		return 0
	}
	return n
}
