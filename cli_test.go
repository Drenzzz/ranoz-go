package main

import (
	"testing"
)

func TestParseCLIArgs_Help(t *testing.T) {
	parsed, err := parseCLIArgs([]string{"--help"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.mode != modeHelp {
		t.Errorf("expected modeHelp, got %d", parsed.mode)
	}
}

func TestParseCLIArgs_HelpShort(t *testing.T) {
	parsed, err := parseCLIArgs([]string{"-h"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.mode != modeHelp {
		t.Errorf("expected modeHelp, got %d", parsed.mode)
	}
}

func TestParseCLIArgs_Version(t *testing.T) {
	parsed, err := parseCLIArgs([]string{"--version"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.mode != modeVersion {
		t.Errorf("expected modeVersion, got %d", parsed.mode)
	}
}

func TestParseCLIArgs_Info(t *testing.T) {
	parsed, err := parseCLIArgs([]string{"--info", "ABC123"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.mode != modeInfo {
		t.Errorf("expected modeInfo, got %d", parsed.mode)
	}
	if parsed.fileID != "ABC123" {
		t.Errorf("expected fileID ABC123, got %s", parsed.fileID)
	}
}

func TestParseCLIArgs_InfoMissingID(t *testing.T) {
	_, err := parseCLIArgs([]string{"--info"})
	if err == nil {
		t.Fatal("expected error for --info without value")
	}
}

func TestParseCLIArgs_SingleFile(t *testing.T) {
	parsed, err := parseCLIArgs([]string{"file.txt"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.mode != modeUpload {
		t.Errorf("expected modeUpload, got %d", parsed.mode)
	}
	if len(parsed.files) != 1 || parsed.files[0] != "file.txt" {
		t.Errorf("expected [file.txt], got %v", parsed.files)
	}
}

func TestParseCLIArgs_MultipleFiles(t *testing.T) {
	parsed, err := parseCLIArgs([]string{"a.png", "b.pdf", "c.zip"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(parsed.files) != 3 {
		t.Errorf("expected 3 files, got %d", len(parsed.files))
	}
}

func TestParseCLIArgs_Workers(t *testing.T) {
	parsed, err := parseCLIArgs([]string{"--workers", "4", "file.txt"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.workers != 4 {
		t.Errorf("expected workers 4, got %d", parsed.workers)
	}
}

func TestParseCLIArgs_WorkersShort(t *testing.T) {
	parsed, err := parseCLIArgs([]string{"-w", "8", "file.txt"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.workers != 8 {
		t.Errorf("expected workers 8, got %d", parsed.workers)
	}
}

func TestParseCLIArgs_WorkersMissingValue(t *testing.T) {
	_, err := parseCLIArgs([]string{"--workers"})
	if err == nil {
		t.Fatal("expected error for --workers without value")
	}
}

func TestParseCLIArgs_WorkersInvalidValue(t *testing.T) {
	_, err := parseCLIArgs([]string{"--workers", "abc", "file.txt"})
	if err == nil {
		t.Fatal("expected error for invalid workers value")
	}
}

func TestParseCLIArgs_WorkersClampedLow(t *testing.T) {
	parsed, _ := parseCLIArgs([]string{"--workers", "0", "file.txt"})
	if parsed.workers != minWorkers {
		t.Errorf("expected workers clamped to %d, got %d", minWorkers, parsed.workers)
	}
}

func TestParseCLIArgs_WorkersClampedHigh(t *testing.T) {
	parsed, _ := parseCLIArgs([]string{"--workers", "100", "file.txt"})
	if parsed.workers != maxWorkers {
		t.Errorf("expected workers clamped to %d, got %d", maxWorkers, parsed.workers)
	}
}

func TestParseCLIArgs_UnknownFlag(t *testing.T) {
	_, err := parseCLIArgs([]string{"--unknown"})
	if err == nil {
		t.Fatal("expected error for unknown flag")
	}
}

func TestParseCLIArgs_InfoWithFiles(t *testing.T) {
	_, err := parseCLIArgs([]string{"--info", "ABC", "file.txt"})
	if err == nil {
		t.Fatal("expected error combining --info with files")
	}
}

func TestParseCLIArgs_HelpWithFiles(t *testing.T) {
	_, err := parseCLIArgs([]string{"--help", "file.txt"})
	if err == nil {
		t.Fatal("expected error combining --help with files")
	}
}

func TestParseCLIArgs_EmptyArgs(t *testing.T) {
	parsed, err := parseCLIArgs([]string{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.mode != modeUpload {
		t.Errorf("expected modeUpload, got %d", parsed.mode)
	}
	if len(parsed.files) != 0 {
		t.Errorf("expected 0 files, got %d", len(parsed.files))
	}
}

func TestParseCLIArgs_DefaultWorkers(t *testing.T) {
	parsed, _ := parseCLIArgs([]string{"file.txt"})
	if parsed.workers != defaultWorkers() {
		t.Errorf("expected default workers %d, got %d", defaultWorkers(), parsed.workers)
	}
}

func TestModeFlagName(t *testing.T) {
	tests := []struct {
		mode commandMode
		want string
	}{
		{modeHelp, "--help"},
		{modeVersion, "--version"},
		{modeUpload, "flag"},
		{modeInfo, "flag"},
	}
	for _, tt := range tests {
		got := modeFlagName(tt.mode)
		if got != tt.want {
			t.Errorf("modeFlagName(%d) = %q, want %q", tt.mode, got, tt.want)
		}
	}
}
