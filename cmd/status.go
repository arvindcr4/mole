package cmd

import (
	"os"

	"github.com/arvind/mole/internal/status"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Live system health dashboard",
	Long:  "Real-time system monitor showing CPU, memory, disk, and network with a health score.",
	RunE: func(cmd *cobra.Command, args []string) error {
		jsonMode, _ := cmd.Flags().GetBool("json")
		if jsonMode || !term.IsTerminal(int(os.Stdout.Fd())) {
			status.PrintSnapshot()
			return nil
		}

		return status.RunTUI()
	},
}

func init() {
	statusCmd.Flags().Bool("json", false, "Output as plain text (non-interactive)")
	rootCmd.AddCommand(statusCmd)
}
