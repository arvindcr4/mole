package cmd

import (
	"fmt"

	"github.com/arvind/mole/internal/clean"
	"github.com/arvind/mole/internal/ui"
	"github.com/spf13/cobra"
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Deep system cleanup",
	Long:  "Remove caches, logs, browser data, dev tool artifacts, thumbnails, and trash.",
	RunE: func(cmd *cobra.Command, args []string) error {
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		fmt.Println()
		fmt.Println(ui.Title.Render("  Mole Clean"))
		fmt.Println()

		results, err := clean.Run(clean.Options{DryRun: dryRun})
		if err != nil {
			return err
		}

		clean.PrintResults(results, dryRun)
		fmt.Println()
		return nil
	},
}

func init() {
	cleanCmd.Flags().BoolP("dry-run", "n", false, "Preview without deleting")
	rootCmd.AddCommand(cleanCmd)
}
