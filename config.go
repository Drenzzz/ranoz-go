package main

import (
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/fatih/color"
)

const defaultBaseURL = "https://ranoz.gg/api/v1/files"

var (
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"
	baseURL   = envOrDefault("RANOZ_BASE_URL", defaultBaseURL)
)

const (
	defaultWorkersConst = 3
	minWorkers          = 1
	maxWorkers          = 32
	defaultMaxRetries   = 2
	apiTimeout          = 30 * time.Second
	uploadClientTimeout = 10 * time.Minute
	maxResponseBody     = 1 << 20 // 1 MB
)

var (
	infoText    = color.New(color.FgCyan).SprintFunc()
	successText = color.New(color.FgGreen).SprintFunc()
	errorText   = color.New(color.FgRed).SprintFunc()

	apiClient    = &http.Client{Timeout: apiTimeout}
	uploadClient = &http.Client{Timeout: uploadClientTimeout}
)

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envIntOrDefault(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func defaultWorkers() int {
	return envIntOrDefault("RANOZ_WORKERS", defaultWorkersConst)
}

func envDefaultMaxRetries() int {
	return envIntOrDefault("RANOZ_RETRIES", defaultMaxRetries)
}
