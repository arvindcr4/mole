package cmd

import (
	"fmt"

	"github.com/arvind/mole/internal/installer"
	"github.com/arvind/mole/internal/ui"
	"github.com/spf13/cobra"
)

var installerCmd = &cobra.Command{
	Use:   "installer",
	Short: "Find and remove installer files",
	Long:  "Scan Downloads, Desktop, and Documents for large installer files (.deb, .rpm, .AppImage, .iso, .zip, etc.).",
	RunE: func(cmd *cobra.Command, args []string) error {
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		fmt.Println()
		fmt.Println(ui.Title.Render("  Mole Installer Cleanup"))
		fmt.Println()

		files, err := installer.Run(installer.Options{DryRun: dryRun})
		if err != nil {
			return err
		}

		installer.PrintResults(files, dryRun)
		fmt.Println()
		return nil
	},
}

func init() {
	installerCmd.Flags().BoolP("dry-run", "n", false, "Preview without deleting")
	rootCmd.AddCommand(installerCmd)
}
