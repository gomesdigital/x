package watcher

import (
	"log"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

// FileWatcher watches a file for changes and triggers callbacks
type FileWatcher struct {
	filePath   string
	watcher    *fsnotify.Watcher
	onChange   func()
	debounce   time.Duration
	lastChange time.Time
	stopChan   chan struct{}
}

// NewFileWatcher creates a new file watcher
func NewFileWatcher(filePath string, onChange func()) (*FileWatcher, error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	fw := &FileWatcher{
		filePath: filePath,
		watcher:  watcher,
		onChange: onChange,
		debounce: 500 * time.Millisecond,
		stopChan: make(chan struct{}),
	}

	return fw, nil
}

// Start begins watching the file
func (fw *FileWatcher) Start() error {
	// Watch the directory containing the file
	dir := filepath.Dir(fw.filePath)
	if err := fw.watcher.Add(dir); err != nil {
		return err
	}

	go fw.watch()
	return nil
}

// watch handles file system events
func (fw *FileWatcher) watch() {
	filename := filepath.Base(fw.filePath)

	for {
		select {
		case event, ok := <-fw.watcher.Events:
			if !ok {
				return
			}

			// Check if the changed file is our config file
			if filepath.Base(event.Name) == filename {
				if event.Op&fsnotify.Write == fsnotify.Write ||
					event.Op&fsnotify.Create == fsnotify.Create {
					// Debounce rapid changes
					now := time.Now()
					if now.Sub(fw.lastChange) > fw.debounce {
						fw.lastChange = now
						// Small delay to ensure file write is complete
						time.Sleep(100 * time.Millisecond)
						fw.onChange()
					}
				}
			}

		case err, ok := <-fw.watcher.Errors:
			if !ok {
				return
			}
			log.Printf("Watcher error: %v", err)

		case <-fw.stopChan:
			return
		}
	}
}

// Stop stops watching the file
func (fw *FileWatcher) Stop() error {
	close(fw.stopChan)
	return fw.watcher.Close()
}
