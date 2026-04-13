package cmd

import (
	"github.com/arvind/mole/internal/analyze"
	"github.com/spf13/cobra"
	"golang.org/x/term"
	"os"
)

var analyzeCmd = &cobra.Command{
	Use:   "analyze [path]",
	Short: "Interactive disk space explorer",
	Long:  "Visual disk usage analyzer with drill-down navigation. Defaults to current directory.",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := ""
		if len(args) > 0 {
			path = args[0]
		}

		jsonMode, _ := cmd.Flags().GetBool("json")
		if jsonMode || !term.IsTerminal(int(os.Stdout.Fd())) {
			analyze.PrintJSON(path)
			return nil
		}

		return analyze.RunTUI(path)
	},
}

func init() {
	analyzeCmd.Flags().Bool("json", false, "Output as plain text (non-interactive)")
	rootCmd.AddCommand(analyzeCmd)
}
