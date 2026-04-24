package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/fatih/color"
	"github.com/schollz/progressbar/v3"
)

const baseURL = "https://ranoz.gg/api/v1/files"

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

type progressReader struct {
	reader io.Reader
	bar    *progressbar.ProgressBar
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
		return nil, fmt.Errorf("API error: %s", string(respBody))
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
		return fmt.Errorf("upload failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

func uploadFile(filename string, showProgress bool) (string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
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
		return nil, fmt.Errorf("API error: %s", string(respBody))
	}

	var result FileInfoResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result.Data, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println(infoText("Usage: ranoz-uploader <filename> [filename2...]"))
		fmt.Println(infoText("       ranoz-uploader --info <file-id>"))
		os.Exit(1)
	}

	if os.Args[1] == "--info" && len(os.Args) >= 3 {
		fileID := os.Args[2]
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

	files := os.Args[1:]
	totalFiles := len(files)

	showFileProgress := totalFiles == 1
	workers := 3
	if totalFiles < workers {
		workers = totalFiles
	}

	type uploadResult struct {
		filename string
		url      string
		err      error
	}

	jobs := make(chan string, totalFiles)
	results := make(chan uploadResult, totalFiles)

	var batchBar *progressbar.ProgressBar
	if totalFiles > 1 {
		batchBar = progressbar.Default(int64(totalFiles), "Uploading files")
	}

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for filename := range jobs {
				url, err := uploadFile(filename, showFileProgress)
				results <- uploadResult{filename: filename, url: url, err: err}
				if batchBar != nil {
					_ = batchBar.Add(1)
				}
			}
		}()
	}

	for _, filename := range files {
		jobs <- filename
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	successCount := 0
	for result := range results {
		if result.err != nil {
			fmt.Printf("%s %s: %v\n", errorText("FAILED"), result.filename, result.err)
			continue
		}
		fmt.Printf("%s %s -> %s\n", successText("OK"), result.filename, successText(result.url))
		successCount++
	}

	fmt.Printf("\n%s %d/%d files uploaded successfully\n", infoText("Completed:"), successCount, totalFiles)
}
