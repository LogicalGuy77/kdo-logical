package main

import (
	"github.com/spf13/cobra"
)

var reportsCmd = &cobra.Command{
	Use:   "reports",
	Short: "Business intelligence reports",
	Long: `Generate business reports (WBR, MBR, QBR).

The reports command group provides access to OpenCode slash commands that generate
business intelligence reports for weekly, monthly, and quarterly reviews.

Available subcommands:
  wbr   Generate a Weekly Business Review report
  mbr   Generate a Monthly Business Review report
  qbr   Generate a Quarterly Business Review report

Examples:
  kdo reports wbr
  kdo reports mbr
  kdo reports qbr`,
}

// wbrCmd generates a Weekly Business Review report.
var wbrCmd = &cobra.Command{
	Use:   "wbr",
	Short: "Generate a Weekly Business Review report",
	Long: `Generate a Weekly Business Review (WBR) report.

The WBR report summarizes the week's progress, key metrics, blockers,
and priorities for the upcoming week.

Examples:
  kdo reports wbr`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("reports", "wbr", []string{})
	},
}

// mbrCmd generates a Monthly Business Review report.
var mbrCmd = &cobra.Command{
	Use:   "mbr",
	Short: "Generate a Monthly Business Review report",
	Long: `Generate a Monthly Business Review (MBR) report.

The MBR report provides a comprehensive monthly summary including
progress against goals, key achievements, and plans for the next month.

Examples:
  kdo reports mbr`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("reports", "mbr", []string{})
	},
}

// qbrCmd generates a Quarterly Business Review report.
var qbrCmd = &cobra.Command{
	Use:   "qbr",
	Short: "Generate a Quarterly Business Review report",
	Long: `Generate a Quarterly Business Review (QBR) report.

The QBR report provides a strategic quarterly summary including
progress against OKRs, major milestones, and planning for the next quarter.

Examples:
  kdo reports qbr`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("reports", "qbr", []string{})
	},
}

func init() {
	rootCmd.AddCommand(reportsCmd)
	reportsCmd.AddCommand(wbrCmd)
	reportsCmd.AddCommand(mbrCmd)
	reportsCmd.AddCommand(qbrCmd)
}
