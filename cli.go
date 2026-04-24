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
	mode    commandMode
	workers int
	fileID  string
	files   []string
}

func printUsage() {
	fmt.Println(infoText("ranoz-uploader - Upload files to Ranoz.gg"))
	fmt.Println()
	fmt.Println(infoText("Usage:"))
	fmt.Println("  ranoz-uploader <file> [file2 ...]")
	fmt.Println("  ranoz-uploader --workers <1-32> <file> [file2 ...]")
	fmt.Println("  ranoz-uploader --info <file-id>")
	fmt.Println("  ranoz-uploader --help")
	fmt.Println("  ranoz-uploader --version")
	fmt.Println()
	fmt.Println(infoText("Examples:"))
	fmt.Println("  ranoz-uploader image.png")
	fmt.Println("  ranoz-uploader image.png doc.pdf archive.zip")
	fmt.Println("  ranoz-uploader --workers 4 image.png doc.pdf")
	fmt.Println("  ranoz-uploader --info ABC123")
	fmt.Println()
	fmt.Println(infoText("Features:"))
	fmt.Println("  - Concurrent multi-file upload")
	fmt.Println("  - Progress display")
	fmt.Println("  - Retry for transient/network failures")
	fmt.Println("  - File validation before upload")
	fmt.Println("  - Colored and structured terminal output")
}

func printVersion() {
	fmt.Printf("ranoz-uploader %s (commit: %s, built: %s)\n", version, commit, buildDate)
}

func parseCLIArgs(args []string) (*parsedArgs, error) {
	parsed := &parsedArgs{
		mode:    modeUpload,
		workers: defaultWorkers,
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
