package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/stringdong/emu/internal/device"
)

func withoutUsed(candidates []string, used []string) []string {
	skip := make(map[string]bool, len(used))
	for _, u := range used {
		skip[u] = true
	}
	var out []string
	for _, c := range candidates {
		if !skip[strings.SplitN(c, "\t", 2)[0]] {
			out = append(out, c)
		}
	}
	return out
}

// completeAvdNames completes AVD names for start/cold/wipe/delete.
func completeAvdNames(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
	names, err := device.GetAvdNames()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return withoutUsed(names, args), cobra.ShellCompDirectiveNoFileComp
}

// completeRunningEmulators completes AVD names and serials of running emulators.
func completeRunningEmulators(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
	running, err := device.GetRunningEmulators()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	var out []string
	for _, e := range running {
		out = append(out, fmt.Sprintf("%s\t%s", e.AvdName, e.Serial), fmt.Sprintf("%s\t%s", e.Serial, e.AvdName))
	}
	return withoutUsed(out, args), cobra.ShellCompDirectiveNoFileComp
}

// completeSerials completes the value of every --serial/-s flag.
func completeSerials(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
	running, err := device.GetRunningEmulators()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	out := make([]string, len(running))
	for i, e := range running {
		out[i] = fmt.Sprintf("%s\t%s", e.Serial, e.AvdName)
	}
	return out, cobra.ShellCompDirectiveNoFileComp
}

// registerSerialCompletion wires completeSerials to every --serial flag in the tree.
func registerSerialCompletion(c *cobra.Command) {
	if c.Flags().Lookup("serial") != nil {
		_ = c.RegisterFlagCompletionFunc("serial", completeSerials)
	}
	for _, sub := range c.Commands() {
		registerSerialCompletion(sub)
	}
}
