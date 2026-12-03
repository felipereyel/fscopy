package config

import (
	"os"
	"strconv"
	"time"

	_ "github.com/joho/godotenv/autoload"
)

type ServerConfigs struct {
	ServerAddress string
	SrcFolder     string
	DestFolder    string
	CopyThrottle  time.Duration
}

// aaaa
func GetServerConfigs() ServerConfigs {
	config := ServerConfigs{}

	config.SrcFolder = os.Getenv("SRC_FOLDER")
	if config.SrcFolder == "" {
		panic("Missing SRC_FOLDER")
	}

	config.DestFolder = os.Getenv("DEST_FOLDER")
	if config.DestFolder == "" {
		panic("Missing DEST_FOLDER")
	}

	envPort := os.Getenv("PORT")
	if envPort != "" {
		config.ServerAddress = ":" + envPort
	} else {
		config.ServerAddress = ":3000"
	}

	envThrottle := os.Getenv("COPY_THROTTLE_MS")
	if envThrottle != "" {
		ms, err := strconv.Atoi(envThrottle)
		if err != nil || ms < 0 {
			panic("Invalid COPY_THROTTLE_MS")
		}
		config.CopyThrottle = time.Duration(ms) * time.Millisecond
	}

	return config
}
