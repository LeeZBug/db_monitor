package core

import (
	"db_monitor/config"
	"fmt"
	oracle "github.com/godoes/gorm-oracle"
	"gorm.io/gorm"
	"strconv"
)

var OracleStatusSqlMap map[string]string = map[string]string{
	"status":        "SELECT 1 FROM DUAL",
	"cur_processes": "SELECT CURRENT_UTILIZATION FROM v$resource_limit WHERE RESOURCE_NAME = 'processes'",
	"max_processes": "SELECT TRIM(LIMIT_VALUE) FROM v$resource_limit WHERE RESOURCE_NAME = 'processes'",
	"cur_sessions":  "SELECT CURRENT_UTILIZATION FROM v$resource_limit WHERE RESOURCE_NAME = 'sessions'",
	"max_sessions":  "SELECT TRIM(LIMIT_VALUE) FROM v$resource_limit WHERE RESOURCE_NAME = 'sessions'",
	"has_lock":      "SELECT count(1) FROM gv$session WHERE wait_class <> 'Idle' AND blocking_session IS NOT NULL AND seconds_in_wait > 600",
	"dg_delay":      "SELECT VALUE FROM v$dataguard_stats WHERE NAME='apply lag'",
}

func getOracleMetrics(dbinfo config.DatabaseConfig, metrics string) {
	options := map[string]string{
		"CONNECTION TIMEOUT": "90",
		"LANGUAGE":           "SIMPLIFIED CHINESE",
		"TERRITORY":          "CHINA",
		"SSL":                "false",
	}
	port, _ := strconv.Atoi(dbinfo.Port)
	dsn := oracle.BuildUrl(dbinfo.Host, port, dbinfo.SID, dbinfo.Username, dbinfo.Password, options)
	dialector := oracle.New(oracle.Config{
		DSN:                       dsn,
		IgnoreCase:                false,
		NamingCaseSensitive:       true,
		VarcharSizeIsCharLength:   true,
		RowNumberAliasForOracle11: "ROW_NUM",
	})
	db, err := gorm.Open(dialector, &gorm.Config{})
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
		rawSql := OracleStatusSqlMap["status"]
		var result intResult
		err = db.Raw(rawSql).Scan(&result).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		fmt.Printf("%v", result)
	case "cur_processes":
		rawSql := OracleStatusSqlMap["cur_processes"]
		var result intResult
		err = db.Raw(rawSql).Scan(&result).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		fmt.Printf("%v", result)
	case "max_processes":
		rawSql := OracleStatusSqlMap["max_processes"]
		var result intResult
		err = db.Raw(rawSql).Scan(&result).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		fmt.Printf("%v", result)
	case "cur_sessions":
		rawSql := OracleStatusSqlMap["cur_sessions"]
		var result intResult
		err = db.Raw(rawSql).Scan(&result).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		fmt.Printf("%v", result)
	case "max_sessions":
		rawSql := OracleStatusSqlMap["max_sessions"]
		var result intResult
		err = db.Raw(rawSql).Scan(&result).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		fmt.Printf("%v", result)
	case "has_lock":
		rawSql := OracleStatusSqlMap["has_lock"]
		var result intResult
		err = db.Raw(rawSql).Scan(&result).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		fmt.Printf("%v", result)
	case "pused_sessions":
		rawSql1 := OracleStatusSqlMap["cur_sessions"]
		rawSql2 := OracleStatusSqlMap["max_sessions"]
		var result1 intResult
		var result2 intResult
		err = db.Raw(rawSql1).Scan(&result1).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		err = db.Raw(rawSql2).Scan(&result2).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		fmt.Printf("%d", 100*result1/result2)
	case "pused_processes":
		rawSql1 := OracleStatusSqlMap["cur_processes"]
		rawSql2 := OracleStatusSqlMap["max_processes"]
		var result1 intResult
		var result2 intResult
		err = db.Raw(rawSql1).Scan(&result1).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		err = db.Raw(rawSql2).Scan(&result2).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		fmt.Printf("%d", 100*result1/result2)
	case "dg_delay":
		rawSql := OracleStatusSqlMap["dg_delay"]
		// var result []map[string]interface{}
		var result string
		err = db.Raw(rawSql).Scan(&result).Error
		if err != nil {
			fmt.Print(err.Error())
		}
		dg_delay, _ := durationToSeconds(result)
		if err != nil {
			fmt.Printf("%v", dg_delay)
		}
		fmt.Printf("%v", dg_delay)
	default:
		fmt.Printf("%s", "There are no metrics you specified")
	}
}

func GetTbsUsed(dbinfo config.DatabaseConfig, tbsName string) {
	options := map[string]string{
		"CONNECTION TIMEOUT": "90",
		"LANGUAGE":           "SIMPLIFIED CHINESE",
		"TERRITORY":          "CHINA",
		"SSL":                "false",
	}
	port, _ := strconv.Atoi(dbinfo.Port)
	dsn := oracle.BuildUrl(dbinfo.Host, port, dbinfo.SID, dbinfo.Username, dbinfo.Password, options)
	dialector := oracle.New(oracle.Config{
		DSN:                       dsn,
		IgnoreCase:                false,
		NamingCaseSensitive:       true,
		VarcharSizeIsCharLength:   true,
		RowNumberAliasForOracle11: "ROW_NUM",
	})
	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		fmt.Print(err.Error())
	}
	sqlDB, err := db.DB()
	if err != nil {
		fmt.Print(err.Error())
	}
	defer sqlDB.Close()

	queryTbsSql := fmt.Sprintf(`
SELECT	
	ROUND(ta.used_percent,2) tbs_pused
FROM
    dba_tablespace_usage_metrics ta
    JOIN dba_tablespaces tb ON ta.tablespace_name = tb.tablespace_name
WHERE ta.tablespace_name ='%s'`,tbsName)
	var result float32
	err = db.Raw(queryTbsSql).Scan(&result).Error
	if err != nil {
		fmt.Print(err.Error())
	}
	fmt.Printf("%v", result)
}

func GetTbsInfo(dbinfo config.DatabaseConfig) []string{
	options := map[string]string{
		"CONNECTION TIMEOUT": "90",
		"LANGUAGE":           "SIMPLIFIED CHINESE",
		"TERRITORY":          "CHINA",
		"SSL":                "false",
	}
	port, _ := strconv.Atoi(dbinfo.Port)
	dsn := oracle.BuildUrl(dbinfo.Host, port, dbinfo.SID, dbinfo.Username, dbinfo.Password, options)
	dialector := oracle.New(oracle.Config{
		DSN:                       dsn,
		IgnoreCase:                false,
		NamingCaseSensitive:       true,
		VarcharSizeIsCharLength:   true,
		RowNumberAliasForOracle11: "ROW_NUM",
	})
	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		fmt.Print(err.Error())
	}
	sqlDB, err := db.DB()
	if err != nil {
		fmt.Print(err.Error())
	}
	defer sqlDB.Close()

	queryTbsSql := `SELECT
    ta.tablespace_name tabs_name
FROM
    dba_tablespace_usage_metrics ta
    JOIN dba_tablespaces tb ON ta.tablespace_name = tb.tablespace_name
WHERE 
    ta.tablespace_name NOT IN('TEMP')
    AND ta.tablespace_name NOT LIKE '%UNDO%'`
	var result []string
	err = db.Raw(queryTbsSql).Scan(&result).Error
	if err != nil {
		fmt.Print(err.Error())
	}
	return result
}