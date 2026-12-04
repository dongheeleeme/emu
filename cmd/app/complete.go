package app

import (
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
)

// CompletePackages completes third-party package names from the target device
// (the --serial flag, or the first running emulator).
func CompletePackages(cmd *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	serial, _ := cmd.Flags().GetString("serial")
	if serial == "" {
		running, err := device.GetRunningEmulators()
		if err != nil || len(running) == 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		serial = running[0].Serial
	}
	return GetThirdPartyApps(serial), cobra.ShellCompDirectiveNoFileComp
}

func completePermissionThenPackage(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	switch len(args) {
	case 0:
		names := make([]string, 0, len(permissionShorthands))
		for k := range permissionShorthands {
			if strings.HasPrefix(k, strings.ToLower(toComplete)) {
				names = append(names, k)
			}
		}
		sort.Strings(names)
		return names, cobra.ShellCompDirectiveNoFileComp
	case 1:
		return CompletePackages(cmd, nil, toComplete)
	}
	return nil, cobra.ShellCompDirectiveNoFileComp
}
