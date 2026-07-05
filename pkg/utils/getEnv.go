package utils

import (
	"os"
	"strconv"
	"time"
)

func GetEnv(key string, defaultValue string) string {
	val, ok := os.LookupEnv(key)
	if !ok {
		val = defaultValue
	}
	return val
}

func GetBoolEnv(key string, defaultValue bool) bool {
	val, ok := os.LookupEnv(key)
	boolVal, err := strconv.ParseBool(val)
	if !ok || err != nil {
		boolVal = defaultValue
	}
	return boolVal
}

func GetIntEnv(key string, defaultValue int) int {
	val, ok := os.LookupEnv(key)
	if !ok {
		return defaultValue
	}
	intVal, err := strconv.ParseInt(val, 10, 32)
	if err == nil {
		defaultValue = int(intVal)
	}
	return defaultValue
}

func GetDurationEnv(key string, defaultValue time.Duration) time.Duration {
	val, ok := os.LookupEnv(key)
	if !ok {
		return defaultValue
	}
	d, err := time.ParseDuration(val)
	if err != nil {
		return defaultValue
	}
	return d
}
