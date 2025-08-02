package cmd

import (
	"db_monitor/config"
	"db_monitor/core"

	"github.com/spf13/cobra"
)

var dbname string
var dbmetrics string
var tbsName string

func statusCmd() *cobra.Command {
	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Display database status",
		Long:  "Display the relevant status information of the specified database",
		Run:   status,
	}
	statusCmd.Flags().StringVarP(&dbname, "name", "n", "", "Database name, from config yaml")
	statusCmd.Flags().StringVarP(&dbmetrics, "metrics", "m", "", `Database metrics,use 
	status|cur_connections|max_connections|has_longtime_process|pused_connections (when database type is mysql)
	status|cur_processes|max_processes|pused_processes|cur_sessions|max_sessions|pused_sessions|has_lock (when database type is oracle)`)
	statusCmd.Flags().StringVarP(&tbsName, "tbsname", "t", "", "Database tablespace name")
	statusCmd.MarkFlagRequired("name")
	// statusCmd.MarkFlagRequired("metrics")
	return statusCmd
}

func status(cmd *cobra.Command, args []string) {
	config := config.InitConfig()
	db := config.Databases[dbname]
	
	if tbsName != "" && db.Type == "oracle" {
		core.GetTbsUsed(db, tbsName)
	} else {
		core.GetStatus(db, dbmetrics)
	}

}
