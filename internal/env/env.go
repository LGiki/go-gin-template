package env

import (
	"os"
	"strings"
)

func IsDevMode() bool {
	return strings.ToUpper(os.Getenv("ENV")) == "DEV"
}
