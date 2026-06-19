package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidateFile_ValidFile(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "test.txt")
	if err := os.WriteFile(tmp, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := validateFile(tmp); err != nil {
		t.Errorf("expected no error for valid file, got: %v", err)
	}
}

func TestValidateFile_NotFound(t *testing.T) {
	err := validateFile("/nonexistent/file.txt")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
	if err.Error() != "file not found" {
		t.Errorf("expected 'file not found', got: %v", err)
	}
}

func TestValidateFile_Directory(t *testing.T) {
	dir := t.TempDir()
	err := validateFile(dir)
	if err == nil {
		t.Fatal("expected error for directory")
	}
	if err.Error() != "path is a directory" {
		t.Errorf("expected 'path is a directory', got: %v", err)
	}
}

func TestValidateFile_PermissionDenied(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "noperm.txt")
	if err := os.WriteFile(tmp, []byte("secret"), 0000); err != nil {
		t.Fatal(err)
	}
	err := validateFile(tmp)
	if err == nil {
		t.Skip("running as root, permission check skipped")
	}
	if err.Error() != "permission denied" {
		t.Errorf("expected 'permission denied', got: %v", err)
	}
}

func TestValidateFiles_Batch(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "valid.txt")
	os.WriteFile(valid, []byte("ok"), 0644)

	files := []string{valid, "/nonexistent/file.txt", dir}
	validFiles, failures := validateFiles(files)

	if len(validFiles) != 1 {
		t.Errorf("expected 1 valid file, got %d", len(validFiles))
	}
	if len(failures) != 2 {
		t.Errorf("expected 2 failures, got %d", len(failures))
	}
}

func TestValidateFiles_AllValid(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "a.txt")
	f2 := filepath.Join(dir, "b.txt")
	os.WriteFile(f1, []byte("a"), 0644)
	os.WriteFile(f2, []byte("b"), 0644)

	files := []string{f1, f2}
	validFiles, failures := validateFiles(files)

	if len(validFiles) != 2 {
		t.Errorf("expected 2 valid files, got %d", len(validFiles))
	}
	if len(failures) != 0 {
		t.Errorf("expected 0 failures, got %d", len(failures))
	}
}

func TestValidateFiles_AllInvalid(t *testing.T) {
	files := []string{"/no/such/file1", "/no/such/file2"}
	validFiles, failures := validateFiles(files)

	if len(validFiles) != 0 {
		t.Errorf("expected 0 valid files, got %d", len(validFiles))
	}
	if len(failures) != 2 {
		t.Errorf("expected 2 failures, got %d", len(failures))
	}
}

func TestValidateFiles_EmptyList(t *testing.T) {
	validFiles, failures := validateFiles([]string{})
	if len(validFiles) != 0 || len(failures) != 0 {
		t.Errorf("expected empty results, got %d valid, %d failures", len(validFiles), len(failures))
	}
}
