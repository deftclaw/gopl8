package lib

import (
	"fmt"
	"os"
	"time"
)

// Message severity formats
var degree = map[byte]string{
	'e': "\033[48;5;160m\033[38;5;255m\033[1m ERROR:%d: %s \033[0m\n",
	'i': "\033[38;5;87m\033[1m Info:%d: %s \033[0m\n",
	'w': "\033[48;5;208m\033[38;5;256m\033[1m WARNING:%d: %s \033[0m\n",
}

// Adds colors to message to indicate severity
func buildMessage(severity, message string, timestamp bool) string { 
	level := []byte(severity)[0]

	if timestamp { return fmt.Sprintf(degree[level], int64(time.Now().Unix()), message) }
	
	return fmt.Sprintf(degree[level], "", message) 
}

// If an error exists write it to screen and log
func Check(err error, timestamp bool) bool {
	if err == nil { return false }
	errm := buildMessage("err", err.Error(), timestamp)

	config, kap := Configure()
	if kap != nil {
		fmt.Printf(buildMessage("err", kap.Error(), timestamp))
		return true
	}

	fmt.Printf(errm)

	_ = WriteLog(
		fmt.Sprintf(errm),
		fmt.Sprintf("%s/error.log", config.Log.Outfile),
		timestamp,
	)
	
	return true
}

// Returns number of bytes written to log file
func WriteLog(message, path string, timestamp bool) int {
	handle, err  := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0666)
	if Check(err, timestamp) { return 0 }

	_, err = handle.WriteString(message)
	if Check(err, timestamp) { return 0 }

	return len(message)
}
