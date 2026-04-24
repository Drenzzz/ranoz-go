package main

import (
	"fmt"
	"os"
	"strconv"
)

func printUsage() {
	fmt.Println(infoText("Usage: ranoz-uploader <filename> [filename2...]"))
	fmt.Println(infoText("       ranoz-uploader --info <file-id>"))
	fmt.Println(infoText("       ranoz-uploader --workers <1-32> <filename> [filename2...]"))
}

func parseCLIArgs(args []string) (int, string, []string, error) {
	workers := defaultWorkers
	fileID := ""
	files := make([]string, 0)

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--workers", "-w":
			if i+1 >= len(args) {
				return 0, "", nil, fmt.Errorf("missing value for %s", arg)
			}
			value, err := strconv.Atoi(args[i+1])
			if err != nil {
				return 0, "", nil, fmt.Errorf("invalid workers value %q", args[i+1])
			}
			workers = value
			i++
		case "--info":
			if i+1 >= len(args) {
				return 0, "", nil, fmt.Errorf("missing file id for --info")
			}
			fileID = args[i+1]
			i++
		default:
			files = append(files, arg)
		}
	}

	if fileID != "" && len(files) > 0 {
		return 0, "", nil, fmt.Errorf("cannot combine --info with upload files")
	}

	if workers < minWorkers {
		fmt.Fprintf(os.Stderr, "%s workers=%d is too low, using %d\n", infoText("Info:"), workers, minWorkers)
		workers = minWorkers
	}
	if workers > maxWorkers {
		fmt.Fprintf(os.Stderr, "%s workers=%d is too high, using %d\n", infoText("Info:"), workers, maxWorkers)
		workers = maxWorkers
	}

	return workers, fileID, files, nil
}
