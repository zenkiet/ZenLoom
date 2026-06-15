package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port        int
	LLMBaseURL  string
	LLMAPIKey   string
	ModelStrong string
	ModelCheap  string
	DataDir     string
}

func Load() Config {
	return Config{
		Port:        envInt("PORT", 8080),
		LLMBaseURL:  env("LLM_BASE_URL", "http://10.10.10.115:8317"),
		LLMAPIKey:   env("LLM_API_KEY", ""),
		ModelStrong: env("MODEL_STRONG", "claude-sonnet-4-5"),
		ModelCheap:  env("MODEL_CHEAP", "claude-haiku-4-5"),
		DataDir:     env("DATA_DIR", "/data"),
	}
}

func (c Config) Addr() string { return fmt.Sprintf(":%d", c.Port) }

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func envInt(k string, d int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return d
}
