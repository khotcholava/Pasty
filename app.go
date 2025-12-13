package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"pasty/database"
	"pasty/models"

	"github.com/atotto/clipboard"
	"github.com/go-vgo/robotgo"
	hook "github.com/robotn/gohook"
	"github.com/vcaesar/screenshot"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx            context.Context
	isVisible      bool
	mu             sync.Mutex
	lastClipboard  string
	clipboardMutex sync.Mutex
	isMonitoring   bool
}

func NewApp() *App {
	return &App{
		isVisible: false,
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Initialize database
	if err := database.InitDB(); err != nil {
		fmt.Printf("ERROR: Failed to initialize database: %v\n", err)
	} else {
		fmt.Println("Database initialized successfully")
	}

	// Set window to full width and position at bottom
	a.setupWindow()

	// Hide the window initially
	wailsruntime.WindowHide(a.ctx)

	// Start clipboard monitoring
	go a.startClipboardMonitor()

	// Start global hotkey listener in a goroutine
	// Note: On macOS, the app needs Accessibility permissions
	// Go to System Settings > Privacy & Security > Accessibility
	// and enable your app to capture global keyboard shortcuts
	go func() {
		// Small delay to ensure app is fully initialized
		// This helps ensure the hook can be properly set up
		a.registerHotkey()
	}()
}

func (a *App) setupWindow() {
	screenWidth, screenHeight := a.getScreenDimensions()

	wailsruntime.WindowSetSize(a.ctx, screenWidth, 350)

	wailsruntime.WindowSetMinSize(a.ctx, screenWidth, 350)
	wailsruntime.WindowSetMaxSize(a.ctx, screenWidth, 350)

	wailsruntime.WindowSetPosition(a.ctx, 0, screenHeight-350)
}

func (a *App) getScreenDimensions() (int, int) {
	bounds := screenshot.GetDisplayBounds(0)
	return bounds.Dx(), bounds.Dy()
}

func (a *App) registerHotkey() {
	// Start the hook listener
	evChan := hook.Start()
	if evChan == nil {
		fmt.Println("ERROR: Failed to start keyboard hook. Check Accessibility permissions!")
		return
	}
	defer hook.End()

	fmt.Println("Hotkey listener started. Waiting for Cmd+Shift+G...")
	fmt.Println("Press Cmd+Shift+G to toggle the window")
	fmt.Println("Debug: All key events will be logged when Cmd is pressed...")
	fmt.Println("NOTE: If no events are detected, ensure the app has Accessibility permissions")

	for ev := range evChan {

		if ev.Kind == hook.KeyDown {
			isGKeychar := ev.Keychar == 'G' || ev.Keychar == 'g'

			isGKeycode := ev.Keycode == 5 || ev.Rawcode == 5

			isGKeycodeZero := (ev.Keycode == 0 || ev.Rawcode == 0) && isGKeychar

			isG := isGKeychar || isGKeycode || isGKeycodeZero

			if isG {
				hasShift := (ev.Mask&0x200) != 0 || (ev.Mask&0x2) != 0 || (ev.Mask&0x1) != 0

				hasCmd := (ev.Mask&0x1000) != 0 || // Most common
					(ev.Mask&0x800) != 0 || // Alternative
					(ev.Mask&0x4000) != 0 || // Another possibility
					(ev.Mask&0x2000) != 0 || // Another possibility
					(ev.Mask&0x8000) != 0 // High bit possibility

				// Log detailed mask breakdown to identify the Command bit
				fmt.Printf("[DEBUG] G key pressed - Keycode: %d, Rawcode: %d, Keychar: %q (%d)\n", ev.Keycode, ev.Rawcode, ev.Keychar, ev.Keychar)
				fmt.Printf("  Mask: 0x%x (%d), Binary: %016b\n", ev.Mask, ev.Mask, ev.Mask)
				fmt.Printf("  Bit breakdown: 0x1000=%v, 0x800=%v, 0x4000=%v, 0x2000=%v, 0x8000=%v\n",
					(ev.Mask&0x1000) != 0, (ev.Mask&0x800) != 0, (ev.Mask&0x4000) != 0,
					(ev.Mask&0x2000) != 0, (ev.Mask&0x8000) != 0)
				fmt.Printf("  Detected: Cmd=%v, Shift=%v\n", hasCmd, hasShift)

				// Check for Cmd+Shift+G combination
				if hasCmd && hasShift {
					fmt.Println("✓ Cmd+Shift+G detected! Toggling window...")
					a.toggleWindow()
				} else if hasShift {
					fmt.Printf("  [INFO] Shift+G detected (no Cmd). Mask bits set:")
					for i := uint16(0); i < 16; i++ {
						bit := uint16(1) << i
						if (ev.Mask & bit) != 0 {
							fmt.Printf(" 0x%x", bit)
						}
					}
					fmt.Println()

					if ev.Mask > 0x200 && hasShift {
						fmt.Printf("  [HINT] Mask value (0x%x) is greater than Shift alone (0x200). Command might be using a different bit.\n", ev.Mask)
					}
				} else if hasCmd {
					fmt.Println("  [INFO] Cmd+G detected (no Shift)")
				}
			}
		}
	}
}

// toggleWindow shows or hides the window
func (a *App) toggleWindow() {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.isVisible {
		wailsruntime.WindowHide(a.ctx)
		a.isVisible = false
	} else {
		// Ensure window is positioned correctly before showing
		a.setupWindow()
		wailsruntime.WindowShow(a.ctx)
		wailsruntime.WindowSetAlwaysOnTop(a.ctx, true)
		a.isVisible = true
	}
}

// startClipboardMonitor starts monitoring the clipboard in a background goroutine
func (a *App) startClipboardMonitor() {
	a.clipboardMutex.Lock()
	if a.isMonitoring {
		a.clipboardMutex.Unlock()
		return
	}
	a.isMonitoring = true
	a.clipboardMutex.Unlock()

	fmt.Println("Clipboard monitor started")

	// Poll clipboard every 500ms
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		a.checkClipboard()
	}
}

// checkClipboard checks the clipboard and saves new content to the database
func (a *App) checkClipboard() {
	currentClipboard, err := clipboard.ReadAll()
	if err != nil {
		// Silently fail - clipboard might be temporarily unavailable
		return
	}

	// Compare with last saved clipboard content
	a.clipboardMutex.Lock()
	if currentClipboard == a.lastClipboard || currentClipboard == "" {
		a.clipboardMutex.Unlock()
		return
	}
	a.clipboardMutex.Unlock()

	// Save to database if content changed
	if err := database.SaveClipboardItem(currentClipboard); err != nil {
		fmt.Printf("ERROR: Failed to save clipboard item: %v\n", err)
		return
	}

	// Update last clipboard
	a.clipboardMutex.Lock()
	a.lastClipboard = currentClipboard
	a.clipboardMutex.Unlock()

	fmt.Printf("Clipboard item saved: %s\n", truncateString(currentClipboard, 50))
}

// truncateString truncates a string to a maximum length
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// GetClipboardHistory retrieves clipboard history items from the database
func (a *App) GetClipboardHistory(limit int) ([]models.ClipboardItem, error) {
	if limit <= 0 {
		limit = 50 // Default limit
	}
	return database.GetClipboardItems(limit)
}
func (a *App) CopyToClipboard(content string) error {
	if err := clipboard.WriteAll(content); err != nil {
		return fmt.Errorf("failed to write to clipboard: %w", err)
	}

	// Update last clipboard to prevent duplicate save
	a.clipboardMutex.Lock()
	a.lastClipboard = content
	a.clipboardMutex.Unlock()

	return nil
}

// CopyAndPaste copies content to clipboard, hides the window, and pastes at cursor
func (a *App) CopyAndPaste(content string) error {
	// Copy to clipboard
	if err := clipboard.WriteAll(content); err != nil {
		return fmt.Errorf("failed to write to clipboard: %w", err)
	}

	// Update last clipboard to prevent duplicate save
	a.clipboardMutex.Lock()
	a.lastClipboard = content
	a.clipboardMutex.Unlock()

	// Hide the window
	a.mu.Lock()
	wailsruntime.WindowHide(a.ctx)
	a.isVisible = false
	a.mu.Unlock()

	// Wait a brief moment for window to hide and focus to return
	time.Sleep(100 * time.Millisecond)

	// Simulate Cmd+V to paste at cursor position
	go func() {
		err := robotgo.KeyTap("v", "cmd")
		if err != nil {
			fmt.Printf("WARNING: Failed to simulate paste: %v\n", err)
		}
	}()

	return nil
}

// DeleteClipboardItem deletes a clipboard item by ID
func (a *App) DeleteClipboardItem(id int64) error {
	return database.DeleteClipboardItem(id)
}

// ClearAllClipboardItems clears all clipboard items from the database
func (a *App) ClearAllClipboardItems() error {
	return database.ClearAll()
}
