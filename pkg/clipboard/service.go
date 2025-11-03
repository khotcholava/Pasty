package clipboard

import (
	"fmt"
	"sync"
	"time"

	"pasty/database"

	"github.com/atotto/clipboard"
)

// Service manages clipboard monitoring and operations
type Service struct {
	lastClipboard  string
	clipboardMutex sync.Mutex
	isMonitoring   bool
}

// NewService creates a new clipboard service
func NewService() *Service {
	return &Service{}
}

// StartMonitoring starts monitoring the clipboard in a background goroutine
func (s *Service) StartMonitoring() {
	s.clipboardMutex.Lock()
	if s.isMonitoring {
		s.clipboardMutex.Unlock()
		return
	}
	s.isMonitoring = true
	s.clipboardMutex.Unlock()

	fmt.Println("Clipboard monitor started")

	// Poll clipboard every 500ms
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		s.checkClipboard()
	}
}

// checkClipboard checks the clipboard and saves new content to the database
func (s *Service) checkClipboard() {
	currentClipboard, err := clipboard.ReadAll()
	if err != nil {
		// Silently fail - clipboard might be temporarily unavailable
		return
	}

	// Compare with last saved clipboard content
	s.clipboardMutex.Lock()
	if currentClipboard == s.lastClipboard || currentClipboard == "" {
		s.clipboardMutex.Unlock()
		return
	}
	s.clipboardMutex.Unlock()

	// Save to database if content changed
	if err := database.SaveClipboardItem(currentClipboard); err != nil {
		fmt.Printf("ERROR: Failed to save clipboard item: %v\n", err)
		return
	}

	// Update last clipboard
	s.clipboardMutex.Lock()
	s.lastClipboard = currentClipboard
	s.clipboardMutex.Unlock()

	fmt.Printf("Clipboard item saved: %s\n", truncateString(currentClipboard, 50))
}

// CopyToClipboard sets the clipboard content
func (s *Service) CopyToClipboard(content string) error {
	if err := clipboard.WriteAll(content); err != nil {
		return fmt.Errorf("failed to write to clipboard: %w", err)
	}

	// Update last clipboard to prevent duplicate save
	s.clipboardMutex.Lock()
	s.lastClipboard = content
	s.clipboardMutex.Unlock()

	return nil
}

// truncateString truncates a string to a maximum length
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
