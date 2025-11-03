package window

import (
	"context"
	"sync"

	"github.com/kbinani/screenshot"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Manager handles window operations
type Manager struct {
	ctx       context.Context
	isVisible bool
	mu        sync.Mutex
}

// NewManager creates a new window manager
func NewManager(ctx context.Context) *Manager {
	return &Manager{
		ctx:       ctx,
		isVisible: false,
	}
}

// Setup configures the window size and position
func (w *Manager) Setup() {
	screenWidth, screenHeight := w.getScreenDimensions()

	wailsruntime.WindowSetSize(w.ctx, screenWidth, 350)
	wailsruntime.WindowSetMinSize(w.ctx, screenWidth, 350)
	wailsruntime.WindowSetMaxSize(w.ctx, screenWidth, 350)
	wailsruntime.WindowSetPosition(w.ctx, 0, screenHeight-350)
}

// Toggle shows or hides the window
func (w *Manager) Toggle() {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.isVisible {
		wailsruntime.WindowHide(w.ctx)
		w.isVisible = false
	} else {
		// Ensure window is positioned correctly before showing
		w.Setup()
		wailsruntime.WindowShow(w.ctx)
		wailsruntime.WindowSetAlwaysOnTop(w.ctx, true)
		w.isVisible = true
	}
}

// Hide hides the window
func (w *Manager) Hide() {
	w.mu.Lock()
	defer w.mu.Unlock()

	wailsruntime.WindowHide(w.ctx)
	w.isVisible = false
}

// IsVisible returns whether the window is currently visible
func (w *Manager) IsVisible() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.isVisible
}

// getScreenDimensions retrieves the screen dimensions
func (w *Manager) getScreenDimensions() (int, int) {
	bounds := screenshot.GetDisplayBounds(0)
	return bounds.Dx(), bounds.Dy()
}

