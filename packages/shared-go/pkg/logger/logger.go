package logger

import "log"

// Info logs a structured info line
func Info(service, msg string) {
	log.Printf("[service=%s] %s", service, msg)
}
