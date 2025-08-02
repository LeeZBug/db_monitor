package core

import (
	"db_monitor/config"
	"fmt"
)

func GetStatus(dbinfo config.DatabaseConfig, metrics string) {
	// fmt.Printf("  类型: %s\n", db.Password)
	// fmt.Printf("  类型: %s\n", db.Type)
	// fmt.Printf("  主机: %s\n", db.Host)
	// fmt.Printf("  端口: %s\n", db.Port)
	// fmt.Printf("  用户名: %s\n", db.Username)
	if dbinfo.Type == "mysql" {
		getMysqlMetrics(dbinfo, metrics)
	}
	if dbinfo.Type == "oracle" {
		getOracleMetrics(dbinfo, metrics)
	}
	if dbinfo.Type == "" {
		fmt.Print("The database you specified does not exist.")
	}
	
}
