package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/schollz/progressbar/v3"
)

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

func uploadToURL(url string, data io.Reader, size int64, bar *progressbar.ProgressBar) error {
	reader := data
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

	uploadData, err := getUploadURL(filepath.Base(filename), size)
	if err != nil {
		return "", err
	}

	var bar *progressbar.ProgressBar
	if showProgress {
		bar = progressbar.DefaultBytes(size, fmt.Sprintf("Uploading %s", filepath.Base(filename)))
	}

	if err := uploadToURL(uploadData.UploadURL, file, size, bar); err != nil {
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
