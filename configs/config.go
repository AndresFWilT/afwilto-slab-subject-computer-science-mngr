package configs

import "os"

// Config holds all runtime configuration for the service.
// Values are resolved from environment variables with sane defaults.
type Config struct {
	Addr string // e.g. ":8081"
}

func Load() Config {
	addr := os.Getenv("SERVER_ADDR")
	if addr == "" {
		addr = ":8081"
	}
	return Config{Addr: addr}
}
