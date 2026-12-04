package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
	cliErrors "github.com/stringdong/emu/internal/errors"
	"github.com/stringdong/emu/internal/exec"
	"github.com/stringdong/emu/internal/prompt"
	"github.com/stringdong/emu/internal/sdk"
)

type systemImage struct {
	PackagePath string
	APILevel    int
	Variant     string
	ABI         string
}

func scanInstalledImages() []systemImage {
	home, err := sdk.GetAndroidHome()
	if err != nil {
		return nil
	}
	sysImagesDir := filepath.Join(home, "system-images")
	apiDirs, err := os.ReadDir(sysImagesDir)
	if err != nil {
		return nil
	}

	apiRe := regexp.MustCompile(`^android-(\d+)$`)
	var images []systemImage

	for _, apiEntry := range apiDirs {
		if !apiEntry.IsDir() {
			continue
		}
		m := apiRe.FindStringSubmatch(apiEntry.Name())
		if m == nil {
			continue
		}
		apiLevel := 0
		fmt.Sscanf(m[1], "%d", &apiLevel)

		apiPath := filepath.Join(sysImagesDir, apiEntry.Name())
		variants, _ := os.ReadDir(apiPath)
		for _, varEntry := range variants {
			if !varEntry.IsDir() {
				continue
			}
			varPath := filepath.Join(apiPath, varEntry.Name())
			abis, _ := os.ReadDir(varPath)
			for _, abiEntry := range abis {
				if !abiEntry.IsDir() {
					continue
				}
				abiPath := filepath.Join(varPath, abiEntry.Name())
				_, err1 := os.Stat(filepath.Join(abiPath, "system.img"))
				_, err2 := os.Stat(filepath.Join(abiPath, "package.xml"))
				if err1 != nil && err2 != nil {
					continue
				}
				images = append(images, systemImage{
					PackagePath: fmt.Sprintf("system-images;android-%d;%s;%s", apiLevel, varEntry.Name(), abiEntry.Name()),
					APILevel:    apiLevel,
					Variant:     varEntry.Name(),
					ABI:         abiEntry.Name(),
				})
			}
		}
	}
	return images
}

func listDeviceProfiles() ([]string, error) {
	avdMgr, err := sdk.GetAvdManagerBin()
	if err != nil {
		return nil, err
	}
	result, err := exec.Run([]string{avdMgr, "list", "device", "-c"}, exec.WithTimeout(15000))
	if err != nil {
		return nil, err
	}
	if result.ReturnCode != 0 {
		return nil, cliErrors.NewCliError("avdmanager list device failed:\n%s", result.Stderr+result.Stdout)
	}

	var pixelDevices, otherDevices []string
	pixelRe := regexp.MustCompile(`(?i)^pixel`)
	pixelNumRe := regexp.MustCompile(`(?i)pixel_?(\d+)`)

	for _, line := range strings.Split(strings.TrimSpace(result.Stdout), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if pixelRe.MatchString(line) {
			pixelDevices = append(pixelDevices, line)
		} else {
			otherDevices = append(otherDevices, line)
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

	return append(pixelDevices, otherDevices...), nil
}

func containsString(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func suggestProfiles(profiles []string, want string) string {
	needle := strings.ToLower(strings.ReplaceAll(want, "_", ""))
	var similar []string
	for _, p := range profiles {
		if strings.Contains(strings.ToLower(strings.ReplaceAll(p, "_", "")), needle) || strings.Contains(needle, strings.ToLower(strings.ReplaceAll(p, "_", ""))) {
			similar = append(similar, p)
		}
	}
	if len(similar) > 0 {
		return "\nDid you mean: " + strings.Join(similar, ", ")
	}
	if len(profiles) > 8 {
		profiles = profiles[:8]
	}
	return "\nExamples: " + strings.Join(profiles, ", ")
}

// cleanAvdManagerOutput drops avdmanager's progress bars and XML-version
// warnings so the actual error is visible.
func cleanAvdManagerOutput(out string) string {
	var kept []string
	for _, line := range strings.Split(out, "\n") {
		l := strings.TrimSpace(line)
		if l == "" || l == "null" || strings.Contains(l, "[====") || strings.Contains(l, "[    ") ||
			strings.HasPrefix(l, "Loading local repository") || strings.HasPrefix(l, "Fetch remote repository") ||
			strings.HasPrefix(l, "Warning: unexpected element") || strings.HasPrefix(l, "Warning: This version only understands SDK XML") {
			continue
		}
		kept = append(kept, l)
	}
	if len(kept) == 0 {
		return "(no details from avdmanager)"
	}
	return strings.Join(kept, "\n")
}

func newCreateCmd() *cobra.Command {
	var nameFlag, imageFlag, deviceFlag string
	var forceFlag, noStart, startFlag bool

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new AVD (interactive wizard)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			hostAbi := sdk.GetHostAbi()

			// --- Resolve system image ---
			var selectedImage systemImage
			if imageFlag != "" {
				re := regexp.MustCompile(`^system-images;android-(\d+);([^;]+);(.+)$`)
				m := re.FindStringSubmatch(imageFlag)
				if m == nil {
					return cliErrors.NewCliError("Invalid image package path: %s\nExpected format: system-images;android-{API};{variant};{ABI}", imageFlag)
				}
				apiLevel := 0
				fmt.Sscanf(m[1], "%d", &apiLevel)
				selectedImage = systemImage{PackagePath: imageFlag, APILevel: apiLevel, Variant: m[2], ABI: m[3]}
			} else {
				color.New(color.Faint).Println("\nScanning installed system images...")
				color.New(color.Faint).Printf("Host architecture: %s (%s)\n", hostAbi, hostAbi)

				images := scanInstalledImages()
				if len(images) == 0 {
					return cliErrors.NewCliError("No system images installed.\nInstall one with sdkmanager, e.g.:\n  sdkmanager \"system-images;android-35;google_apis;%s\"", hostAbi)
				}

				sort.Slice(images, func(i, j int) bool {
					aMatch, bMatch := 1, 1
					if images[i].ABI == hostAbi {
						aMatch = 0
					}
					if images[j].ABI == hostAbi {
						bMatch = 0
					}
					if aMatch != bMatch {
						return aMatch < bMatch
					}
					return images[i].APILevel > images[j].APILevel
				})

				color.Green("%d image(s) found.\n", len(images))

				choices := make([]string, len(images))
				for i, img := range images {
					star := ""
					if img.ABI == hostAbi {
						star = color.YellowString(" ★ recommended")
					}
					choices[i] = fmt.Sprintf("Android %d (%s) - %s%s", img.APILevel, img.Variant, img.ABI, star)
				}

				selected, err := prompt.PromptSelectFromList("Select system image", choices)
				if err != nil {
					return err
				}
				for i, c := range choices {
					if c == selected {
						selectedImage = images[i]
						break
					}
				}
			}

			// --- Resolve device profile ---
			var selectedDevice string
			if deviceFlag != "" {
				selectedDevice = deviceFlag
				// Fail early with suggestions instead of after avdmanager's slow repository fetch.
				if profiles, err := listDeviceProfiles(); err == nil && len(profiles) > 0 {
					if !containsString(profiles, deviceFlag) {
						return cliErrors.NewCliError("Unknown device profile '%s'.%s", deviceFlag, suggestProfiles(profiles, deviceFlag))
					}
				}
			} else {
				color.New(color.Faint).Println("\nLoading device profiles...")
				devices, err := listDeviceProfiles()
				if err != nil {
					return err
				}
				if len(devices) == 0 {
					return cliErrors.NewCliError("No device profiles found.")
				}
				selectedDevice, err = prompt.PromptSelectFromList("Select device profile", devices)
				if err != nil {
					return err
				}
			}

			// --- Resolve AVD name ---
			sanitizeRe := regexp.MustCompile(`[^a-zA-Z0-9._-]`)
			defaultName := sanitizeRe.ReplaceAllString(fmt.Sprintf("%s_API_%d", selectedDevice, selectedImage.APILevel), "_")
			var avdName string
			if nameFlag != "" {
				avdName = nameFlag
			} else {
				var err error
				avdName, err = prompt.PromptInput("AVD name", defaultName)
				if err != nil {
					return err
				}
				if strings.TrimSpace(avdName) == "" {
					avdName = defaultName
				}
			}

			// Check for existing AVD
			existingAvds, err := device.GetAvdNames()
			if err != nil {
				return err
			}
			exists := false
			for _, a := range existingAvds {
				if a == avdName {
					exists = true
					break
				}
			}
			if exists && !forceFlag {
				overwrite, err := prompt.PromptConfirm(fmt.Sprintf("AVD '%s' already exists. Overwrite?", avdName))
				if err != nil {
					return err
				}
				if !overwrite {
					color.Yellow("Aborted.")
					return nil
				}
			}

			// --- Summary ---
			bold := color.New(color.Bold)
			cyan := color.New(color.FgCyan)
			bold.Println("\nAVD Configuration:")
			fmt.Printf("  Name:    %s\n", cyan.Sprint(avdName))
			fmt.Printf("  Device:  %s\n", cyan.Sprint(selectedDevice))
			fmt.Printf("  Image:   %s\n", cyan.Sprint(selectedImage.PackagePath))
			fmt.Printf("  API:     %s\n", cyan.Sprint(selectedImage.APILevel))
			fmt.Printf("  ABI:     %s\n", cyan.Sprint(selectedImage.ABI))
			fmt.Println()

			nonInteractive := nameFlag != "" && imageFlag != "" && deviceFlag != ""
			if !nonInteractive {
				proceed, err := prompt.PromptConfirm("Create this AVD?")
				if err != nil {
					return err
				}
				if !proceed {
					color.Yellow("Aborted.")
					return nil
				}
			}

			// --- Create AVD ---
			bold.Println("Creating AVD...")
			avdMgr, err := sdk.GetAvdManagerBin()
			if err != nil {
				return err
			}

			createCmd := []string{avdMgr, "create", "avd", "-n", avdName, "-k", selectedImage.PackagePath, "--device", selectedDevice}
			if exists {
				createCmd = append(createCmd, "--force")
			}

			createResult, err := exec.RunWithStdin(createCmd, "no\n")
			if err != nil {
				return err
			}
			if createResult.ReturnCode != 0 {
				return cliErrors.NewCliError("avdmanager create avd failed (exit %d):\n%s", createResult.ReturnCode, cleanAvdManagerOutput(createResult.Stdout+"\n"+createResult.Stderr))
			}

			color.New(color.Bold, color.FgGreen).Printf("[ok] AVD '%s' created successfully!\n", avdName)

			// --- Optionally start ---
			if noStart {
				return nil
			}
			shouldStart := startFlag
			if !shouldStart && !nonInteractive {
				var err error
				shouldStart, err = prompt.PromptConfirm("Start emulator now?")
				if err != nil {
					return err
				}
			}
			if shouldStart {
				return device.StartEmulator(avdName, nil)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&nameFlag, "name", "", "AVD name (skip name prompt)")
	cmd.Flags().StringVar(&imageFlag, "image", "", "system image package path (skip image prompt)")
	cmd.Flags().StringVar(&deviceFlag, "device", "", "device profile (skip device prompt)")
	cmd.Flags().BoolVar(&forceFlag, "force", false, "overwrite existing AVD without asking")
	cmd.Flags().BoolVar(&noStart, "no-start", false, "do not offer to start emulator after creation")
	cmd.Flags().BoolVar(&startFlag, "start", false, "start the emulator after creation without asking (default when --name, --image and --device are all given: don't start)")

	return cmd
}
