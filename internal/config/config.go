package config

import (
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "github.com/joho/godotenv/autoload"
)

type PairConfig struct {
	Name       string
	SrcFolder  string
	DestFolder string
}

type ServerConfigs struct {
	ServerAddress string
	CopyThrottle  time.Duration
	Pairs         []PairConfig
}

func GetServerConfigs() ServerConfigs {
	config := ServerConfigs{}

	config.Pairs = parsePairs()

	config.ServerAddress = ":3000"
	if envPort := os.Getenv("PORT"); envPort != "" {
		config.ServerAddress = ":" + envPort
	}

	if envThrottle := os.Getenv("COPY_THROTTLE_MS"); envThrottle != "" {
		ms, err := strconv.Atoi(envThrottle)
		if err != nil || ms < 0 {
			panic("Invalid COPY_THROTTLE_MS")
		}
		config.CopyThrottle = time.Duration(ms) * time.Millisecond
	}

	return config
}

// parsePairs scans the environment for FOLDER_PAIR_<NAME>=src:dest variables.
// NAME must be a C_IDENTIFIER-compatible suffix (letters, digits, underscore,
// not starting with a digit) so the variables are safe in Kubernetes manifests.
// Paths are split on the first colon, so they cannot contain ':' themselves.
func parsePairs() []PairConfig {
	values := make(map[string]string)

	for _, entry := range os.Environ() {
		name, value, ok := strings.Cut(entry, "=")
		if !ok || !strings.HasPrefix(name, "FOLDER_PAIR_") {
			continue
		}

		pair := strings.TrimPrefix(name, "FOLDER_PAIR_")
		if !validPairName(pair) {
			panic("Invalid pair name in " + name + ": suffix must contain only letters, digits or underscore and not start with a digit")
		}
		if _, dup := values[strings.ToLower(pair)]; dup {
			panic("Duplicate pair name: " + name)
		}

		src, dest, found := strings.Cut(value, ":")
		if !found || src == "" || dest == "" {
			panic("Invalid " + name + ": expected <src>:<dest>")
		}
		values[strings.ToLower(pair)] = value
	}

	if len(values) == 0 {
		panic("Missing FOLDER_PAIR_ variables")
	}

	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)

	pairs := make([]PairConfig, 0, len(names))
	for _, name := range names {
		src, dest, _ := strings.Cut(values[name], ":")
		pairs = append(pairs, PairConfig{Name: name, SrcFolder: src, DestFolder: dest})
	}
	return pairs
}

func validPairName(name string) bool {
	for i, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_':
		case i > 0 && r >= '0' && r <= '9':
		default:
			return false
		}
	}
	return name != ""
}
