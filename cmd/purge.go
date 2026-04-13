package cmd

import (
	"fmt"

	"github.com/arvind/mole/internal/purge"
	"github.com/arvind/mole/internal/ui"
	"github.com/spf13/cobra"
)

var purgeCmd = &cobra.Command{
	Use:   "purge [paths...]",
	Short: "Remove project build artifacts",
	Long:  "Scan project directories and remove build artifacts like node_modules, target, dist, venv, __pycache__, etc.",
	RunE: func(cmd *cobra.Command, args []string) error {
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		fmt.Println()
		fmt.Println(ui.Title.Render("  Mole Purge"))
		fmt.Println()

		opts := purge.Options{DryRun: dryRun, Paths: args}

		fmt.Println("  Scanning for build artifacts...")
		items, err := purge.Run(opts)
		if err != nil {
			return err
		}

		fmt.Println()
		purge.PrintResults(items, dryRun)
		fmt.Println()
		return nil
	},
}

func init() {
	purgeCmd.Flags().BoolP("dry-run", "n", false, "Preview without deleting")
	rootCmd.AddCommand(purgeCmd)
}
