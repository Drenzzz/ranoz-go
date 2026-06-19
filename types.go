package main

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

type validationResult struct {
	filename string
	err      error
}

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

type jsonFileResult struct {
	Name   string `json:"name"`
	URL    string `json:"url,omitempty"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

type jsonUploadOutput struct {
	Files   []jsonFileResult `json:"files"`
	Summary jsonSummary      `json:"summary"`
}

type jsonSummary struct {
	Total   int `json:"total"`
	Success int `json:"success"`
	Failed  int `json:"failed"`
}
