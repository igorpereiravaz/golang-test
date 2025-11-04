package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

var config = map[string]string{

	//general
	"SERVICE_NAME":    "golang-test",
	"SERVICE_VERSION": "1.0.0",
	"LOG_LEVEL":       "debug",
	"ENV":             "local",

	//http server
	"HTTP_PORT":                        "9000",
	"HTTP_SERVER_READ_TIMEOUT_MILLIS":  "6000",
	"HTTP_SERVER_WRITE_TIMEOUT_MILLIS": "6000",

	//http client
	"HTTP_CLIENT_DEFAULT_TIMEOUT": "120s",
	"HTTP_POOL_SIZE":              "10",

	"APP_CMD": "http",

	//postgres
	"POSTGRES_HOST":     "localhost",
	"POSTGRES_PORT":     "5432",
	"POSTGRES_USER":     "postgres",
	"POSTGRES_PASSWORD": "postgres",
	"POSTGRES_DB":       "mydb",

	//Business rules
	"TEMP_MANAGER_ID": "019a41fb-4aed-73b2-9ae0-37f813c1d516",
}

func GetString(key string) string {
	v := os.Getenv(key)
	if v == "" {
		return config[key]
	}
	return v
}

func GetInt(key string) int {
	v := GetString(key)
	i, err := strconv.Atoi(v)
	if err != nil {
		panic(err)
	}
	return i
}

func GetBool(key string) bool {
	v := GetString(key)
	return strings.ToLower(v) == "true"
}

func GetDuration(key string) time.Duration {
	t, err := time.ParseDuration(GetString(key))
	if err != nil {
		panic(err)
	}
	return t
}

func GetDurationMillis(key string) time.Duration {
	return time.Duration(GetInt(key)) * time.Millisecond
}

func GetFloat(key string) float64 {
	v := GetString(key)
	i, err := strconv.ParseFloat(v, 64)
	if err != nil {
		panic(err)
	}
	return i
}

func Set(key, value string) {
	config[key] = value
}
