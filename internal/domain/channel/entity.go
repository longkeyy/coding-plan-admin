package channel

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// HeaderMap is a JSON-serialized map of HTTP header key→value pairs for GORM.
// A value of "" means the header should be removed from the forwarded request.
type HeaderMap map[string]string

func (h HeaderMap) Value() (driver.Value, error) {
	if h == nil {
		return "{}", nil
	}
	b, err := json.Marshal(h)
	return string(b), err
}

func (h *HeaderMap) Scan(value interface{}) error {
	if value == nil {
		*h = HeaderMap{}
		return nil
	}
	var b []byte
	switch v := value.(type) {
	case string:
		b = []byte(v)
	case []byte:
		b = v
	default:
		return fmt.Errorf("unsupported type: %T", value)
	}
	return json.Unmarshal(b, h)
}

// StringSlice is a JSON-serialized string slice for GORM
type StringSlice []string

func (s StringSlice) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	b, err := json.Marshal(s)
	return string(b), err
}

func (s *StringSlice) Scan(value interface{}) error {
	if value == nil {
		*s = []string{}
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case string:
		bytes = []byte(v)
	case []byte:
		bytes = v
	default:
		return fmt.Errorf("unsupported type: %T", value)
	}
	return json.Unmarshal(bytes, s)
}

type Channel struct {
	ID        uint      `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Name             string       `gorm:"not null;size:128"`
	Type             ProviderType `gorm:"not null"`
	BaseURL          string       `gorm:"size:512"`
	AnthropicBaseURL string       `gorm:"size:512"` // Anthropic-compatible endpoint
	APIKey           string       `gorm:"not null"` // AES encrypted
	Models           StringSlice  `gorm:"type:text"` // supported model list
	ExtraHeaders     HeaderMap    `gorm:"type:text"` // custom headers to add/replace/remove (value="" means remove)
	ForceModel       string       `gorm:"size:128"`  // if set, override model field in every forwarded request
	ForceUserID      string       `gorm:"size:256"`  // if set, replace the userid portion in user_XXXX_account__ pattern

	Priority int `gorm:"default:0"`
	Weight   int `gorm:"default:1"`
	Status   int `gorm:"default:1"` // 1=enabled 0=disabled

	// Aggregated stats (denormalized for fast queries)
	TotalCalls     int64 `gorm:"default:0"`
	TotalInputTok  int64 `gorm:"default:0"`
	TotalOutputTok int64 `gorm:"default:0"`
}

func (c *Channel) IsEnabled() bool {
	return c.Status == 1
}

func (c *Channel) EffectiveBaseURL() string {
	if c.BaseURL != "" {
		return c.BaseURL
	}
	return c.Type.DefaultURL()
}

func (c *Channel) EffectiveAnthropicBaseURL() string {
	if c.AnthropicBaseURL != "" {
		return c.AnthropicBaseURL
	}
	return c.Type.DefaultAnthropicURL()
}
