package usage

import "time"

type Log struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `gorm:"index"      json:"created_at"`

	TokenID   uint   `gorm:"index;not null" json:"token_id"`
	ChannelID uint   `gorm:"index;not null" json:"channel_id"`
	Model     string `gorm:"index;size:128" json:"model"`

	// Metering: coding plan bills by count + we also track tokens
	RequestCount int `gorm:"default:1" json:"request_count"`
	InputTokens  int `gorm:"default:0" json:"input_tokens"`
	OutputTokens int `gorm:"default:0" json:"output_tokens"`

	// Request metadata
	Duration   int    `json:"duration"`
	StatusCode int    `json:"status_code"`
	Error      string `gorm:"size:512"  json:"error"`
	IP         string `gorm:"size:64"   json:"ip"`
	UserAgent  string `gorm:"size:256"  json:"user_agent"`
}
