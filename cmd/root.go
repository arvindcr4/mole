package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var version = "0.1.0"

var rootCmd = &cobra.Command{
	Use:   "mo",
	Short: "Mole - Deep clean and optimize your system",
	Long: `Mole (mo) is a cross-platform system maintenance CLI tool.
Combines cleanup, optimization, disk analysis, and system monitoring.

Works on Linux and Windows.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println()
		fmt.Println("  Mole v" + version + " - Deep clean and optimize your system")
		fmt.Println()
		fmt.Println("  Commands:")
		fmt.Println("    mo clean      Deep system cleanup (caches, logs, browser data)")
		fmt.Println("    mo purge      Remove project build artifacts (node_modules, target, etc.)")
		fmt.Println("    mo optimize   Run system optimizations (DNS, TRIM, journal, etc.)")
		fmt.Println("    mo analyze    Interactive disk space explorer")
		fmt.Println("    mo status     Live system health dashboard")
		fmt.Println("    mo installer  Find and remove installer files")
		fmt.Println()
		fmt.Println("  Use --dry-run with any destructive command to preview changes.")
		fmt.Println("  Run 'mo <command> --help' for more information.")
		fmt.Println()
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
}
