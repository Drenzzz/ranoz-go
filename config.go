package main

import (
	"net/http"
	"time"

	"github.com/fatih/color"
)

const baseURL = "https://ranoz.gg/api/v1/files"

var (
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"
)

const (
	defaultWorkers      = 3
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
