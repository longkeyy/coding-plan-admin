package usage

import "time"

type Log struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `gorm:"index"      json:"created_at"`

	TokenID    uint   `gorm:"index;not null" json:"token_id"`
	ChannelID  uint   `gorm:"index;not null" json:"channel_id"`
	Model      string `gorm:"index;size:128" json:"model"`
	ForceModel string `gorm:"size:128"       json:"force_model"` // actual model sent to upstream (empty if no override)

	// Metering: coding plan bills by count + we also track tokens
	RequestCount int `gorm:"default:1"  json:"request_count"`
	InputTokens  int `gorm:"default:0"  json:"input_tokens"`
	OutputTokens int `gorm:"default:0"  json:"output_tokens"`

	// Request detail
	IsStream        bool   `gorm:"default:false" json:"is_stream"`
	RequestPreview  string `gorm:"size:512"      json:"request_preview"`  // first user message, truncated
	RequestHeaders  string `gorm:"type:text"     json:"request_headers"`  // request headers (JSON)
	ResponseHeaders string `gorm:"type:text"     json:"response_headers"` // response headers (JSON)
	RequestBody     string `gorm:"type:text"     json:"request_body"`     // full request body (JSON)
	ResponseBody    string `gorm:"type:text"     json:"response_body"`    // full response body (JSON or SSE)

	// Request metadata
	Duration   int    `json:"duration"`
	StatusCode int    `json:"status_code"`
	Error      string `gorm:"size:512"  json:"error"`
	IP         string `gorm:"size:64"   json:"ip"`
	UserAgent  string `gorm:"size:256"  json:"user_agent"`
}
