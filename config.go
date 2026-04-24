package main

import "github.com/fatih/color"

const baseURL = "https://ranoz.gg/api/v1/files"

var (
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"
)

const (
	defaultWorkers = 3
	minWorkers     = 1
	maxWorkers     = 32
)

var (
	infoText    = color.New(color.FgCyan).SprintFunc()
	successText = color.New(color.FgGreen).SprintFunc()
	errorText   = color.New(color.FgRed).SprintFunc()
)
