package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type commandMode int

const (
	modeUpload commandMode = iota
	modeInfo
	modeHelp
	modeVersion
)

type parsedArgs struct {
	mode     commandMode
	workers  int
	retries  int
	jsonMode bool
	fileID   string
	files    []string
}

func printUsage() {
	fmt.Println(infoText("ranoz-go - Upload files to Ranoz.gg"))
	fmt.Println()
	fmt.Println(infoText("Usage:"))
	fmt.Println("  ranoz-go <file> [file2 ...]")
	fmt.Println("  ranoz-go --workers <1-32> <file> [file2 ...]")
	fmt.Println("  ranoz-go --retries <0-10> <file> [file2 ...]")
	fmt.Println("  ranoz-go --info <file-id>")
	fmt.Println("  ranoz-go --help")
	fmt.Println("  ranoz-go --version")
	fmt.Println("  ranoz-go --json <file> [file2 ...]")
	fmt.Println()
	fmt.Println(infoText("Examples:"))
	fmt.Println("  ranoz-go image.png")
	fmt.Println("  ranoz-go image.png doc.pdf archive.zip")
	fmt.Println("  ranoz-go --workers 4 image.png doc.pdf")
	fmt.Println("  ranoz-go --info ABC123")
	fmt.Println()
	fmt.Println(infoText("Features:"))
	fmt.Println("  - Concurrent multi-file upload")
	fmt.Println("  - Progress display")
	fmt.Println("  - Retry for transient/network failures")
	fmt.Println("  - File validation before upload")
	fmt.Println("  - Colored and structured terminal output")
	fmt.Println()
	fmt.Println(infoText("Environment Variables:"))
	fmt.Println("  RANOZ_BASE_URL   API base URL (default: https://ranoz.gg/api/v1/files)")
	fmt.Println("  RANOZ_WORKERS    Default worker count (default: 3)")
	fmt.Println("  RANOZ_RETRIES    Default retry count (default: 2)")
}

func printVersion() {
	fmt.Printf("ranoz-go %s (commit: %s, built: %s)\n", version, commit, buildDate)
}

func parseCLIArgs(args []string) (*parsedArgs, error) {
	parsed := &parsedArgs{
		mode:    modeUpload,
		workers: defaultWorkers(),
		retries: envDefaultMaxRetries(),
		files:   make([]string, 0),
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--workers", "-w":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("missing value for %s", arg)
			}
			value, err := strconv.Atoi(args[i+1])
			if err != nil {
				return nil, fmt.Errorf("invalid workers value %q", args[i+1])
			}
			parsed.workers = value
			i++
		case "--retries":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("missing value for --retries")
			}
			value, err := strconv.Atoi(args[i+1])
			if err != nil {
				return nil, fmt.Errorf("invalid retries value %q", args[i+1])
			}
			parsed.retries = value
			i++
		case "--info":
			if i+1 >= len(args) {
				return nil, fmt.Errorf("missing file id for --info")
			}
			parsed.mode = modeInfo
			parsed.fileID = args[i+1]
			i++
		case "--help", "-h":
			parsed.mode = modeHelp
		case "--version", "-v":
			parsed.mode = modeVersion
		case "--json":
			parsed.jsonMode = true
		default:
			if strings.HasPrefix(arg, "-") {
				return nil, fmt.Errorf("unknown flag %q", arg)
			}
			parsed.files = append(parsed.files, arg)
		}
	}

	if parsed.mode == modeInfo && len(parsed.files) > 0 {
		return nil, fmt.Errorf("cannot combine --info with upload files")
	}

	if (parsed.mode == modeHelp || parsed.mode == modeVersion) && (parsed.fileID != "" || len(parsed.files) > 0) {
		return nil, fmt.Errorf("cannot combine %s with other arguments", modeFlagName(parsed.mode))
	}

	if parsed.workers < minWorkers {
		fmt.Fprintf(os.Stderr, "%s workers=%d is too low, using %d\n", infoText("Info:"), parsed.workers, minWorkers)
		parsed.workers = minWorkers
	}
	if parsed.workers > maxWorkers {
		fmt.Fprintf(os.Stderr, "%s workers=%d is too high, using %d\n", infoText("Info:"), parsed.workers, maxWorkers)
		parsed.workers = maxWorkers
	}
	if parsed.retries < 0 {
		fmt.Fprintf(os.Stderr, "%s retries=%d is negative, using 0\n", infoText("Info:"), parsed.retries)
		parsed.retries = 0
	}
	if parsed.retries > 10 {
		fmt.Fprintf(os.Stderr, "%s retries=%d is too high, using 10\n", infoText("Info:"), parsed.retries)
		parsed.retries = 10
	}

	return parsed, nil
}

func modeFlagName(mode commandMode) string {
	switch mode {
	case modeHelp:
		return "--help"
	case modeVersion:
		return "--version"
	default:
		return "flag"
	}
}
