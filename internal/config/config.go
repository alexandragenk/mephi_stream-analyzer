package config

import (
	"os"
	"strconv"
)

type Config struct {
	HTTPAddr string
	BufSize  int
}

func Load() Config {
	addr := os.Getenv("HTTP_ADDR")

	if addr == "" {
		addr = ":8080"
	}
	bufSize := 10000
	if v := os.Getenv("BUF_SIZE"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			bufSize = parsed
		}
	}

	return Config{
		HTTPAddr: addr,
		BufSize:  bufSize,
	}
}
