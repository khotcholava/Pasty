package models

import "time"

// ClipboardItem represents a single clipboard entry
type ClipboardItem struct {
	ID          int64  `json:"id"`
	Content     string `json:"content"`
	ContentType string `json:"contentType"`
	CreatedAt   string `json:"createdAt"` // ISO8601 string format
	Preview     string `json:"preview"`
}

// GeneratePreview creates a preview string from content (first 100 chars)
func (c *ClipboardItem) GeneratePreview() {
	if len(c.Content) > 100 {
		c.Preview = c.Content[:100] + "..."
	} else {
		c.Preview = c.Content
	}
}

// SetCreatedAt sets the CreatedAt field from a time.Time
func (c *ClipboardItem) SetCreatedAt(t time.Time) {
	c.CreatedAt = t.Format(time.RFC3339)
}
