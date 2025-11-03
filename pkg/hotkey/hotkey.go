package hotkey

import (
	"fmt"

	hook "github.com/robotn/gohook"
)

// Handler manages global hotkey registration
type Handler struct {
	toggleCallback func()
}

// NewHandler creates a new hotkey handler
func NewHandler(toggleCallback func()) *Handler {
	return &Handler{
		toggleCallback: toggleCallback,
	}
}

// Register starts listening for hotkey combinations
func (h *Handler) Register() {
	// Start the hook listener
	evChan := hook.Start()
	if evChan == nil {
		fmt.Println("ERROR: Failed to start keyboard hook. Check Accessibility permissions!")
		return
	}

	fmt.Printf("evChan: %v", evChan)
	defer hook.End()

	for ev := range evChan {
		if ev.Kind == hook.KeyDown {
			isVKeychar := ev.Keychar == 'V' || ev.Keychar == 'v'
			isVKeycode := ev.Keycode == 9 || ev.Rawcode == 9
			isVKeycodeZero := (ev.Keycode == 0 || ev.Rawcode == 0) && isVKeychar
			isV := isVKeychar || isVKeycode || isVKeycodeZero
			isEscape := ev.Keycode == 1 || ev.Rawcode == 1

			if isV {
				hasShift := (ev.Mask&0x200) != 0 || (ev.Mask&0x2) != 0 || (ev.Mask&0x1) != 0
				hasCmd := (ev.Mask&0x1000) != 0 || // Most common
					(ev.Mask&0x800) != 0 || // Alternative
					(ev.Mask&0x4000) != 0 || // Another possibility
					(ev.Mask&0x2000) != 0 || // Another possibility
					(ev.Mask&0x8000) != 0 // High bit possibility

				// Check for Cmd+Shift+V combination
				if hasCmd && hasShift {
					h.toggleCallback()
				} else if hasShift {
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
				}
			} else if isEscape {
				h.toggleCallback()
			}
		}
	}
}
