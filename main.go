package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fatih/color"
	"github.com/schollz/progressbar/v3"
)

const baseURL = "https://ranoz.gg/api/v1/files"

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

type UploadURLResponse struct {
	Success bool   `json:"success"`
	Data    Data   `json:"data"`
	Error   string `json:"error,omitempty"`
}

type Data struct {
	URL       string `json:"url"`
	UploadURL string `json:"upload_url"`
}

type FileInfoResponse struct {
	Success bool     `json:"success"`
	Data    FileInfo `json:"data"`
}

type FileInfo struct {
	ID        string `json:"id"`
	Filename  string `json:"filename"`
	Size      int64  `json:"size"`
	URL       string `json:"url"`
	CreatedAt string `json:"created_at"`
}

type HTTPStatusError struct {
	op     string
	status int
	body   []byte
}

func (e *HTTPStatusError) Error() string {
	switch e.status {
	case http.StatusBadRequest:
		return fmt.Sprintf("%s failed: bad request (%s)", e.op, summarizeBody(e.body))
	case http.StatusUnauthorized:
		return fmt.Sprintf("%s failed: unauthorized", e.op)
	case http.StatusForbidden:
		xmlCode := extractXMLCode(e.body)
		if xmlCode != "" {
			return fmt.Sprintf("%s failed: forbidden (%s)", e.op, xmlCode)
		}
		return fmt.Sprintf("%s failed: forbidden", e.op)
	case http.StatusNotFound:
		return fmt.Sprintf("%s failed: not found", e.op)
	case http.StatusTooManyRequests:
		return fmt.Sprintf("%s failed: rate limited", e.op)
	default:
		if e.status >= 500 {
			return fmt.Sprintf("%s failed: server error (%d)", e.op, e.status)
		}
		return fmt.Sprintf("%s failed: HTTP %d (%s)", e.op, e.status, summarizeBody(e.body))
	}
}

func summarizeBody(body []byte) string {
	msg := strings.TrimSpace(string(body))
	if msg == "" {
		return "empty response body"
	}
	if len(msg) > 160 {
		return msg[:160] + "..."
	}
	return msg
}

func extractXMLCode(body []byte) string {
	msg := string(body)
	start := strings.Index(msg, "<Code>")
	end := strings.Index(msg, "</Code>")
	if start == -1 || end == -1 || end <= start+6 {
		return ""
	}
	return msg[start+6 : end]
}

func apiError(op string, status int, body []byte) error {
	return &HTTPStatusError{op: op, status: status, body: body}
}

func shouldRetry(err error) bool {
	var statusErr *HTTPStatusError
	if errors.As(err, &statusErr) {
		if statusErr.status == http.StatusTooManyRequests {
			return true
		}
		return statusErr.status >= 500
	}

	var netErr interface{ Timeout() bool }
	if errors.As(err, &netErr) {
		return true
	}

	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "connection reset") || strings.Contains(msg, "temporary")
}

func validateFile(filename string) error {
	info, err := os.Stat(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("file not found")
		}
		if errors.Is(err, os.ErrPermission) {
			return fmt.Errorf("permission denied")
		}
		return fmt.Errorf("cannot access file: %w", err)
	}

	if info.IsDir() {
		return fmt.Errorf("path is a directory")
	}

	if info.Mode()&os.ModeType != 0 {
		return fmt.Errorf("unsupported file type")
	}

	file, err := os.Open(filename)
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return fmt.Errorf("permission denied")
		}
		return fmt.Errorf("cannot open file: %w", err)
	}
	_ = file.Close()

	return nil
}

func validateFiles(files []string) ([]string, []validationResult) {
	valid := make([]string, 0, len(files))
	failures := make([]validationResult, 0)

	for _, filename := range files {
		if err := validateFile(filename); err != nil {
			failures = append(failures, validationResult{filename: filename, err: err})
			continue
		}
		valid = append(valid, filename)
	}

	return valid, failures
}

type progressReader struct {
	reader io.Reader
	bar    *progressbar.ProgressBar
}

type validationResult struct {
	filename string
	err      error
}

func (pr *progressReader) Read(p []byte) (int, error) {
	n, err := pr.reader.Read(p)
	if n > 0 {
		pr.bar.Add(n)
	}
	return n, err
}

func getUploadURL(filename string, size int64) (*Data, error) {
	payload := map[string]interface{}{
		"filename": filename,
		"size":     size,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(baseURL+"/upload_url", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to request upload URL: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, apiError("get upload URL", resp.StatusCode, respBody)
	}

	var result UploadURLResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result.Data, nil
}

func uploadToURL(url string, data []byte, size int64, bar *progressbar.ProgressBar) error {
	var reader io.Reader = bytes.NewReader(data)
	if bar != nil {
		reader = &progressReader{reader: reader, bar: bar}
	}

	req, err := http.NewRequest(http.MethodPut, url, reader)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.ContentLength = size
	req.Header.Set("Content-Length", fmt.Sprintf("%d", size))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to upload file: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return apiError("upload", resp.StatusCode, body)
	}

	return nil
}

func uploadFile(filename string, showProgress bool) (string, error) {
	file, err := os.Open(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("file not found: %s", filename)
		}
		if errors.Is(err, os.ErrPermission) {
			return "", fmt.Errorf("permission denied: %s", filename)
		}
		return "", fmt.Errorf("failed to open file %s: %w", filename, err)
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("failed to get file info: %w", err)
	}

	size := fileInfo.Size()
	data, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	uploadData, err := getUploadURL(filepath.Base(filename), size)
	if err != nil {
		return "", err
	}

	var bar *progressbar.ProgressBar
	if showProgress {
		bar = progressbar.DefaultBytes(size, fmt.Sprintf("Uploading %s", filepath.Base(filename)))
	}

	if err := uploadToURL(uploadData.UploadURL, data, size, bar); err != nil {
		return "", err
	}

	return uploadData.URL, nil
}

func uploadFileWithRetry(filename string, showProgress bool, maxRetries int) (string, error) {
	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		url, err := uploadFile(filename, showProgress)
		if err == nil {
			return url, nil
		}

		lastErr = err
		if attempt == maxRetries || !shouldRetry(err) {
			break
		}

		delaySec := int(math.Pow(2, float64(attempt)))
		if delaySec < 1 {
			delaySec = 1
		}
		fmt.Fprintf(os.Stderr, "%s %s (attempt %d/%d), retrying in %ds\n", infoText("Retry:"), filepath.Base(filename), attempt+1, maxRetries+1, delaySec)
		time.Sleep(time.Duration(delaySec) * time.Second)
	}

	return "", lastErr
}

func getFile(fileID string) (*FileInfo, error) {
	resp, err := http.Get(baseURL + "/" + fileID)
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, apiError("get file info", resp.StatusCode, respBody)
	}

	var result FileInfoResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result.Data, nil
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

func main() {
	if len(os.Args) < 2 {
		fmt.Println(infoText("Usage: ranoz-uploader <filename> [filename2...]"))
		fmt.Println(infoText("       ranoz-uploader --info <file-id>"))
		fmt.Println(infoText("       ranoz-uploader --workers <1-32> <filename> [filename2...]"))
		os.Exit(1)
	}

	workers, fileID, files, err := parseCLIArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s %v\n", errorText("Invalid arguments:"), err)
		os.Exit(1)
	}

	if fileID != "" {
		info, err := getFile(fileID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s %v\n", errorText("Error getting file:"), err)
			os.Exit(1)
		}
		fmt.Printf("%s\n  ID: %s\n  Filename: %s\n  Size: %d bytes\n  URL: %s\n  Created: %s\n",
			infoText("File Info:"),
			info.ID, info.Filename, info.Size, info.URL, info.CreatedAt)
		return
	}

	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, errorText("No files provided."))
		os.Exit(1)
	}

	files, validationFailures := validateFiles(files)
	for _, failure := range validationFailures {
		fmt.Printf("%s %s: %v\n", errorText("INVALID"), failure.filename, failure.err)
	}
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, errorText("No valid files to upload."))
		os.Exit(1)
	}

	totalFiles := len(files)

	showFileProgress := totalFiles == 1
	if totalFiles < workers {
		workers = totalFiles
	}

	fmt.Fprintf(os.Stderr, "%s using %d worker(s)\n", infoText("Info:"), workers)

	type uploadJob struct {
		index    int
		filename string
	}

	type uploadResult struct {
		index    int
		filename string
		url      string
		err      error
	}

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
				url, err := uploadFileWithRetry(job.filename, showFileProgress, 2)
				results <- uploadResult{index: job.index, filename: job.filename, url: url, err: err}
				if batchBar != nil {
					_ = batchBar.Add(1)
				}
			}
		}()
	}

	for i, filename := range files {
		jobs <- uploadJob{index: i, filename: filename}
	}
	close(jobs)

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
