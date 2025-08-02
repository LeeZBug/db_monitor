package cmd

import (
	"encoding/json"
	"fmt"

	"db_monitor/config"
	"db_monitor/core"
	"github.com/spf13/cobra"
)

type DiscoveryInfo struct {
	Data []DatabaseInfo `json:"data"`
}

type DatabaseInfo struct {
	DATABASESYSTEM string `json:"{#DATABASE_SYSTEM}"`
	DATABASEROLE   string `json:"{#DATABASE_ROLE},omitempty"`
	DATABASETBS    string `json:"{#DATABASE_TBS},omitempty"`
	Type           string `json:"type,omitempty"`
}

var dbtype string
var dbrole string

func discoveryCmd() *cobra.Command {
	discoveryCmd := &cobra.Command{
		Use:   "discovery",
		Short: "Discovery all database from db.conf",
		Long:  "Get all database configuration info from db.conf and print zabbix discovery format json",
		Run:   discovery,
	}
	discoveryCmd.AddCommand(discoveryTbsCmd())
	discoveryCmd.Flags().StringVarP(&dbtype, "dbtype", "t", "", "Filter database by type")
	discoveryCmd.Flags().StringVarP(&dbrole, "dbrole", "r", "", "Filter database by role")
	discoveryCmd.MarkFlagRequired("dbtype")
	return discoveryCmd
}

func discovery(cmd *cobra.Command, args []string) {
	var discoveryDatabaseInfo DatabaseInfo
	var discoveryInfo DiscoveryInfo
	var fileterConfig config.Config

	config := config.InitConfig()
	if dbrole != "" {
		fileterConfig = config.FilterType(dbtype).FilterRole(dbrole)
	}
	fileterConfig = config.FilterType(dbtype)
	for name, dbinfo := range fileterConfig.Databases {
		discoveryDatabaseInfo.DATABASESYSTEM = name
		discoveryDatabaseInfo.DATABASEROLE = dbinfo.Role
		discoveryDatabaseInfo.Type = dbinfo.Type
		discoveryInfo.Data = append(discoveryInfo.Data, discoveryDatabaseInfo)
	}
	jsonBytes, err := json.Marshal(discoveryInfo)
	if err != nil {
		fmt.Println("json marshal error:", err)
		return
	}
	fmt.Print(string(jsonBytes))
}


func discoveryTbsCmd() *cobra.Command {
	discoveryCmd := &cobra.Command{
		Use:   "tbs",
		Short: "Discovery tbs info from oracle in db.conf",
		Long:  "Get oracle database tbs info from and print zabbix discovery format json",
		Run:   discoveryTbs,
	}
	return discoveryCmd
}

func discoveryTbs(cmd *cobra.Command, args []string){
	var discoveryDatabaseInfo DatabaseInfo
	var discoveryInfo DiscoveryInfo
	var fileterConfig config.Config

	config := config.InitConfig()
	fileterConfig = config.FilterType("oracle").FilterRole("master")
	for name, dbinfo := range fileterConfig.Databases {
		// fmt.Println(dbinfo)
		discoveryDatabaseInfo.DATABASESYSTEM = name
		// discoveryDatabaseInfo.DATABASEROLE = dbinfo.Role
		// discoveryDatabaseInfo.Type = dbinfo.Type
		tbsInfo := core.GetTbsInfo(dbinfo)
		for _,v :=range tbsInfo{
			discoveryDatabaseInfo.DATABASETBS = v
			discoveryInfo.Data = append(discoveryInfo.Data, discoveryDatabaseInfo)
		}
	}
	jsonBytes, err := json.Marshal(discoveryInfo)
	if err != nil {
		fmt.Println("json marshal error:", err)
		return
	}		
	fmt.Print(string(jsonBytes))
	
}