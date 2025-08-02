package cmd

import (
	"github.com/spf13/cobra"
)

func NewDbMonitorCommand() *cobra.Command {
	cmds := &cobra.Command{
		Use:   "db_monitor",
		Short: "A simple CLI that can get database status",
		Long:  "db_monitor is a command-line interface for get database monitor info",
	}
	cmds.AddCommand(discoveryCmd())
	cmds.AddCommand(statusCmd())
	return cmds
}
