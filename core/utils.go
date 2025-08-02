package core

import (
	"fmt"
	"strings"
	"time"
)
func durationToSeconds(timeStr string) (int, error) {
	timeStr = strings.TrimPrefix(timeStr, "+00 ")
	// fmt.Print(timeStr)
	layout := time.TimeOnly

	t, err := time.Parse(layout, timeStr)
	if err != nil {
		fmt.Print(err.Error())
		return 9999, err
	}
	
	hours := t.Hour()
	minutes := t.Minute()
	seconds := t.Second()
	
	return hours*3600 + minutes*60 + seconds, nil
}