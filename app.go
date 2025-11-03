package main

import (
	"context"
	"fmt"

	"pasty/database"
	"pasty/models"
	"pasty/pkg/clipboard"
	"pasty/pkg/hotkey"
	"pasty/pkg/window"
)

type App struct {
	ctx              context.Context
	windowManager    *window.Manager
	clipboardService *clipboard.Service
	hotkeyHandler    *hotkey.Handler
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Initialize database
	if err := database.InitDB(); err != nil {
		fmt.Printf("ERROR: Failed to initialize database: %v\n", err)
	} else {
		fmt.Println("Database initialized successfully")
	}

	// Initialize services
	a.windowManager = window.NewManager(ctx)
	a.clipboardService = clipboard.NewService()

	// Set window to full width and position at bottom
	a.windowManager.Setup()

	// Hide the window initially
	a.windowManager.Hide()

	// Start clipboard monitoring
	go a.clipboardService.StartMonitoring()

	// Start global hotkey listener in a goroutine
	// Note: On macOS, the app needs Accessibility permissions
	// Go to System Settings > Privacy & Security > Accessibility
	// and enable your app to capture global keyboard shortcuts
	go func() {
		// Small delay to ensure app is fully initialized
		// This helps ensure the hook can be properly set up
		a.hotkeyHandler = hotkey.NewHandler(a.toggleWindow)
		a.hotkeyHandler.Register()
	}()
}

// toggleWindow shows or hides the window
func (a *App) toggleWindow() {
	a.windowManager.Toggle()
}

// GetClipboardHistory retrieves clipboard history items from the database
func (a *App) GetClipboardHistory(limit int) ([]models.ClipboardItem, error) {
	if limit <= 0 {
		limit = 50 // Default limit
	}
	return database.GetClipboardItems(limit)
}

// CopyToClipboard sets the clipboard content
func (a *App) CopyToClipboard(content string) error {
	return a.clipboardService.CopyToClipboard(content)
}

// DeleteClipboardItem removes a clipboard item by ID
func (a *App) DeleteClipboardItem(id int64) error {
	return database.DeleteClipboardItem(id)
}

// ClearAllClipboardItems removes all clipboard items from the database
func (a *App) ClearAllClipboardItems() error {
	return database.ClearAll()
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}
