package core

import (
	"db_monitor/config"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var MysqlStatusSqlMap map[string]string = map[string]string{
	"status":               "SELECT 1",
	"cur_connections":      "SHOW GLOBAL STATUS LIKE 'Threads_connected'",
	"max_connections":      "SHOW VARIABLES LIKE 'max_connections'",
	"has_longtime_process": "SELECT count(*) FROM processlist WHERE COMMAND not in ('Binlog Dump','Daemon','Sleep','Binlog Dump GTID') and TIME > 1800 and USER !='system user'",
	"slave_status":         "SHOW SLAVE STATUS",
}

type intResult int
type connecResult struct {
	VariableName string `gorm:"column:Variable_name"`
	Value        int    `gorm:"column:Value"`
}
type slaveResult struct {
	SlaveIoRunning      string `gorm:"column:Slave_IO_Running"`
	SlaveSqlRunning     string `gorm:"column:Slave_SQL_Running"`
	SecondsBehindMaster int    `gorm:"column:Seconds_Behind_Master"`
}

func getMysqlMetrics(dbinfo config.DatabaseConfig, metrics string) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/information_schema?charset=utf8&parseTime=True&loc=Local&timeout=10s", dbinfo.Username, dbinfo.Password, dbinfo.Host, dbinfo.Port)
	// fmt.Print(dsn)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Print(err.Error())
	}

	sqlDB, err := db.DB()
	if err != nil {
		fmt.Print(err.Error())
	}
	defer sqlDB.Close()
	switch metrics {
	case "status":
		rawSql := MysqlStatusSqlMap["status"]
		var result intResult
		err = db.Raw(rawSql).Scan(&result).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		fmt.Printf("%v", result)
	case "cur_connections":
		rawSql := MysqlStatusSqlMap["cur_connections"]
		var result connecResult
		err = db.Raw(rawSql).Scan(&result).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		fmt.Printf("%v", result.Value)
	case "max_connections":
		rawSql := MysqlStatusSqlMap["max_connections"]
		var result connecResult
		err = db.Raw(rawSql).Scan(&result).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		fmt.Printf("%v", result.Value)
	case "pused_connections":
		rawSql1 := MysqlStatusSqlMap["cur_connections"]
		rawSql2 := MysqlStatusSqlMap["max_connections"]

		var result1 connecResult
		var result2 connecResult
		err = db.Raw(rawSql1).Scan(&result1).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		err = db.Raw(rawSql2).Scan(&result2).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		// fmt.Print(result1.Value,result2.Value)
		fmt.Printf("%d", 100*result1.Value/result2.Value)
	case "has_longtime_process":
		rawSql := MysqlStatusSqlMap["has_longtime_process"]
		var result intResult
		// 该块注释区域为调试用,可查看获取的结果
		// var result []map[string]interface{}
		err = db.Raw(rawSql).Scan(&result).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		// for _, row := range result {
		// 	for col, val := range row {
		// 		fmt.Printf("%s: %v\n", col, val)
		// 	}
		// 	fmt.Println("------------------")
		// }
		fmt.Printf("%v", result)
	case "slave_status":
		rawSql := MysqlStatusSqlMap["slave_status"]
		var result slaveResult
		err = db.Raw(rawSql).Scan(&result).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		if result.SlaveIoRunning == "Yes" && result.SlaveSqlRunning == "Yes" {
			fmt.Print(1)
		} else {
			fmt.Print(0)
		}
	case "slave_behind_second":
		rawSql := MysqlStatusSqlMap["slave_status"]
		var result slaveResult
		err = db.Raw(rawSql).Scan(&result).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		fmt.Printf("%d", result.SecondsBehindMaster)
	default:
		fmt.Printf("%s", "There are no metrics you specified")
	}
}
