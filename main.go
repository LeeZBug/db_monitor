package main

import (
	"db_monitor/cmd"
	"fmt"
	"os"
)

func main() {
	cmd := cmd.NewDbMonitorCommand()
	if err := cmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
