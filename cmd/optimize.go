package cmd

import (
	"fmt"

	"github.com/arvind/mole/internal/optimize"
	"github.com/arvind/mole/internal/ui"
	"github.com/spf13/cobra"
)

var optimizeCmd = &cobra.Command{
	Use:   "optimize",
	Short: "Run system optimizations",
	Long:  "Flush DNS, TRIM SSDs, vacuum journal logs, rebuild font cache, clear page cache, and more.",
	RunE: func(cmd *cobra.Command, args []string) error {
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		fmt.Println()
		fmt.Println(ui.Title.Render("  Mole Optimize"))
		fmt.Println()

		results := optimize.Run(optimize.Options{DryRun: dryRun})
		optimize.PrintResults(results, dryRun)
		fmt.Println()
		return nil
	},
}

func init() {
	optimizeCmd.Flags().BoolP("dry-run", "n", false, "Preview without making changes")
	rootCmd.AddCommand(optimizeCmd)
}
