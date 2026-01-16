package watcher

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewFileWatcher(t *testing.T) {
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.txt")

	// Create test file
	if err := os.WriteFile(testFile, []byte("initial"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	fw, err := NewFileWatcher(testFile, func() {})
	if err != nil {
		t.Fatalf("NewFileWatcher failed: %v", err)
	}
	defer fw.Stop()

	if fw.filePath != testFile {
		t.Errorf("filePath = %s, want %s", fw.filePath, testFile)
	}
	if fw.watcher == nil {
		t.Error("watcher should not be nil")
	}
}

func TestFileWatcherDetectsChanges(t *testing.T) {
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.txt")

	// Create test file
	if err := os.WriteFile(testFile, []byte("initial"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	changeChan := make(chan struct{}, 1)
	fw, err := NewFileWatcher(testFile, func() {
		select {
		case changeChan <- struct{}{}:
		default:
		}
	})
	if err != nil {
		t.Fatalf("NewFileWatcher failed: %v", err)
	}
	defer fw.Stop()

	// Set low debounce for testing
	fw.debounce = 50 * time.Millisecond

	if err := fw.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Wait for watcher to be ready
	time.Sleep(100 * time.Millisecond)

	// Modify the file
	if err := os.WriteFile(testFile, []byte("modified"), 0644); err != nil {
		t.Fatalf("Failed to modify test file: %v", err)
	}

	// Wait for change detection
	select {
	case <-changeChan:
		// Success
	case <-time.After(2 * time.Second):
		t.Error("File change was not detected")
	}
}

func TestFileWatcherStop(t *testing.T) {
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.txt")

	if err := os.WriteFile(testFile, []byte("initial"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	fw, err := NewFileWatcher(testFile, func() {})
	if err != nil {
		t.Fatalf("NewFileWatcher failed: %v", err)
	}

	if err := fw.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Stop should not panic
	err = fw.Stop()
	if err != nil {
		t.Errorf("Stop returned error: %v", err)
	}
}

func TestFileWatcherDebounce(t *testing.T) {
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.txt")

	if err := os.WriteFile(testFile, []byte("initial"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	changeCount := 0
	fw, err := NewFileWatcher(testFile, func() {
		changeCount++
	})
	if err != nil {
		t.Fatalf("NewFileWatcher failed: %v", err)
	}
	defer fw.Stop()

	// Set debounce to prevent multiple rapid fires
	fw.debounce = 500 * time.Millisecond

	if err := fw.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	time.Sleep(100 * time.Millisecond)

	// Rapidly modify file multiple times
	for i := 0; i < 5; i++ {
		os.WriteFile(testFile, []byte("modified"+string(rune(i))), 0644)
		time.Sleep(50 * time.Millisecond) // Less than debounce
	}

	time.Sleep(700 * time.Millisecond)

	// Due to debounce, we should only get 1-2 callbacks max
	if changeCount > 2 {
		t.Errorf("Expected max 2 change callbacks due to debounce, got %d", changeCount)
	}
}
