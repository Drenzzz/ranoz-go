package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/schollz/progressbar/v3"
)

func humanSize(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.1f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func printFilePreview(files []string) {
	var totalSize int64
	type fileInfo struct {
		name string
		size int64
	}
	infos := make([]fileInfo, 0, len(files))

	for _, f := range files {
		stat, err := os.Stat(f)
		if err != nil {
			continue
		}
		infos = append(infos, fileInfo{name: filepath.Base(f), size: stat.Size()})
		totalSize += stat.Size()
	}

	fmt.Println(infoText("Files to upload:"))
	for _, fi := range infos {
		fmt.Printf("  %-40s %s\n", fi.name, humanSize(fi.size))
	}
	fmt.Printf("  %-40s %s\n", "Total", humanSize(totalSize))
	fmt.Println()
}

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
		return runInfo(ctx, parsed.fileID, parsed.jsonMode)
	}

	if len(parsed.files) == 0 {
		fmt.Fprintln(os.Stderr, errorText("No files provided."))
		return 1
	}

	validFiles, validationFailures := validateFiles(parsed.files)
	for _, failure := range validationFailures {
		if parsed.jsonMode {
			continue
		}
		fmt.Printf("%s %s: %v\n", errorText("INVALID"), failure.filename, failure.err)
	}
	if len(validFiles) == 0 {
		fmt.Fprintln(os.Stderr, errorText("No valid files to upload."))
		return 1
	}

	runUpload(ctx, validFiles, parsed.workers, parsed.retries, parsed.jsonMode)
	return 0
}

func runInfo(ctx context.Context, fileID string, jsonMode bool) int {
	info, err := getFile(ctx, fileID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s %v\n", errorText("Error getting file:"), err)
		return 1
	}

	if jsonMode {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(info)
		return 0
	}

	fmt.Printf("%s\n  ID: %s\n  Filename: %s\n  Size: %s\n  URL: %s\n  Created: %s\n",
		infoText("File Info:"),
		info.ID, info.Filename, humanSize(info.Size), info.URL, info.CreatedAt)
	return 0
}

func runUpload(ctx context.Context, files []string, workers int, retries int, jsonMode bool) {
	totalFiles := len(files)
	showFileProgress := totalFiles == 1 && !jsonMode

	if totalFiles < workers {
		workers = totalFiles
	}

	if !jsonMode {
		fmt.Fprintf(os.Stderr, "%s using %d worker(s)\n", infoText("Info:"), workers)
		fmt.Println()
		printFilePreview(files)
	}

	jobs := make(chan uploadJob, totalFiles)
	results := make(chan uploadResult, totalFiles)

	var batchBar *progressbar.ProgressBar
	if totalFiles > 1 && !jsonMode {
		batchBar = progressbar.NewOptions64(
			int64(totalFiles),
			progressbar.OptionSetDescription("Uploading files"),
			progressbar.OptionSetWriter(os.Stderr),
			progressbar.OptionShowCount(),
			progressbar.OptionClearOnFinish(),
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

	if jsonMode {
		output := jsonUploadOutput{
			Files: make([]jsonFileResult, 0, totalFiles),
		}
		for _, result := range orderedResults {
			fr := jsonFileResult{Name: filepath.Base(result.filename)}
			if result.err != nil {
				fr.Status = "failed"
				fr.Error = result.err.Error()
				failCount++
			} else {
				fr.Status = "ok"
				fr.URL = result.url
				successCount++
			}
			output.Files = append(output.Files, fr)
		}
		output.Summary = jsonSummary{Total: totalFiles, Success: successCount, Failed: failCount}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(output)
		return
	}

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

	if failCount == totalFiles {
		fmt.Fprintln(os.Stderr, errorText("Hint: All uploads failed. Check your internet connection or try again later."))
	} else if failCount > 0 {
		fmt.Fprintln(os.Stderr, infoText("Hint: Some uploads failed. Retry with --retries or check file extensions."))
	}
}
