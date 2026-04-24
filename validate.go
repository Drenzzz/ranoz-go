package main

import (
	"errors"
	"fmt"
	"os"
)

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
