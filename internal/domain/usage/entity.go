package usage

import "time"

type Log struct {
	ID        uint      `gorm:"primaryKey"`
	CreatedAt time.Time `gorm:"index"`

	TokenID   uint   `gorm:"index;not null"`
	ChannelID uint   `gorm:"index;not null"`
	Model     string `gorm:"index;size:128"`

	// Metering: coding plan bills by count + we also track tokens
	RequestCount int `gorm:"default:1"`
	InputTokens  int `gorm:"default:0"`
	OutputTokens int `gorm:"default:0"`

	// Request metadata
	Duration   int    // ms
	StatusCode int
	Error      string `gorm:"size:512"`
	IP         string `gorm:"size:64"`
	UserAgent  string `gorm:"size:256"`
}
