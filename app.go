package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/schollz/progressbar/v3"
)

func runCLI(args []string) int {
	if len(args) < 1 {
		printUsage()
		return 0
	}

	parsed, err := parseCLIArgs(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s %v\n", errorText("Invalid arguments:"), err)
		return 1
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	switch parsed.mode {
	case modeHelp:
		printUsage()
		return 0
	case modeVersion:
		printVersion()
		return 0
	case modeInfo:
		return runInfo(ctx, parsed.fileID)
	}

	if len(parsed.files) == 0 {
		fmt.Fprintln(os.Stderr, errorText("No files provided."))
		return 1
	}

	validFiles, validationFailures := validateFiles(parsed.files)
	for _, failure := range validationFailures {
		fmt.Printf("%s %s: %v\n", errorText("INVALID"), failure.filename, failure.err)
	}
	if len(validFiles) == 0 {
		fmt.Fprintln(os.Stderr, errorText("No valid files to upload."))
		return 1
	}

	runUpload(ctx, validFiles, parsed.workers, parsed.retries)
	return 0
}

func runInfo(ctx context.Context, fileID string) int {
	info, err := getFile(ctx, fileID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s %v\n", errorText("Error getting file:"), err)
		return 1
	}

	fmt.Printf("%s\n  ID: %s\n  Filename: %s\n  Size: %d bytes\n  URL: %s\n  Created: %s\n",
		infoText("File Info:"),
		info.ID, info.Filename, info.Size, info.URL, info.CreatedAt)
	return 0
}

func runUpload(ctx context.Context, files []string, workers int, retries int) {
	totalFiles := len(files)
	showFileProgress := totalFiles == 1

	if totalFiles < workers {
		workers = totalFiles
	}

	fmt.Fprintf(os.Stderr, "%s using %d worker(s)\n", infoText("Info:"), workers)

	jobs := make(chan uploadJob, totalFiles)
	results := make(chan uploadResult, totalFiles)

	var batchBar *progressbar.ProgressBar
	if totalFiles > 1 {
		batchBar = progressbar.NewOptions64(
			int64(totalFiles),
			progressbar.OptionSetDescription("Uploading files"),
			progressbar.OptionSetWriter(os.Stderr),
		)
	}

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				if ctx.Err() != nil {
					results <- uploadResult{index: job.index, filename: job.filename, err: ctx.Err()}
					if batchBar != nil {
						_ = batchBar.Add(1)
					}
					continue
				}
				url, err := uploadFileWithRetry(ctx, job.filename, showFileProgress, retries)
				results <- uploadResult{index: job.index, filename: job.filename, url: url, err: err}
				if batchBar != nil {
					_ = batchBar.Add(1)
				}
			}
		}()
	}

	go func() {
		for i, filename := range files {
			select {
			case jobs <- uploadJob{index: i, filename: filename}:
			case <-ctx.Done():
				break
			}
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	orderedResults := make([]uploadResult, totalFiles)
	for result := range results {
		orderedResults[result.index] = result
	}

	failCount := 0
	successCount := 0
	fmt.Println()
	for _, result := range orderedResults {
		name := filepath.Base(result.filename)
		if result.err != nil {
			fmt.Printf("%s %-36s %v\n", errorText("FAILED"), name, result.err)
			failCount++
			continue
		}
		fmt.Printf("%s %-36s %s\n", successText("OK"), name, successText(result.url))
		successCount++
	}

	fmt.Printf("\n%s %d/%d succeeded, %d failed\n", infoText("Completed:"), successCount, totalFiles, failCount)
}
