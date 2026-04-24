package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

const baseURL = "https://ranoz.gg/api/v1/files"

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

func uploadToURL(url string, data []byte, size int64) error {
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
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

func uploadFile(filename string) (string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("failed to get file info: %w", err)
	}

	data, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	uploadData, err := getUploadURL(filename, fileInfo.Size())
	if err != nil {
		return "", err
	}

	if err := uploadToURL(uploadData.UploadURL, data, fileInfo.Size()); err != nil {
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
		fmt.Println("Usage: ranoz-uploader <filename>")
		fmt.Println("       ranoz-uploader --info <file_id>")
		os.Exit(1)
	}

	if os.Args[1] == "--info" && len(os.Args) >= 3 {
		fileID := os.Args[2]
		info, err := getFile(fileID)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("File Info:\n  ID: %s\n  Filename: %s\n  Size: %d bytes\n  URL: %s\n  Created: %s\n",
			info.ID, info.Filename, info.Size, info.URL, info.CreatedAt)
		return
	}

	filename := os.Args[1]

	url, err := uploadFile(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Upload failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("File uploaded successfully!\nURL: %s\n", url)
}
