package token

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// IntSlice for storing allowed channel IDs
type IntSlice []uint

func (s IntSlice) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	b, err := json.Marshal(s)
	return string(b), err
}

func (s *IntSlice) Scan(value interface{}) error {
	if value == nil {
		*s = []uint{}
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

type Token struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Name string `gorm:"not null;size:128" json:"name"`
	Key  string `gorm:"uniqueIndex;not null;size:64" json:"key"`

	// Quota limits (0 = unlimited)
	QuotaRPM     int   `gorm:"default:0" json:"quota_rpm"`
	QuotaMonthly int64 `gorm:"default:0" json:"quota_monthly"`

	// Usage stats (denormalized)
	UsedCalls     int64 `gorm:"default:0" json:"used_calls"`
	UsedInputTok  int64 `gorm:"default:0" json:"used_input_tok"`
	UsedOutputTok int64 `gorm:"default:0" json:"used_output_tok"`

	// Access control
	AllowedChannels IntSlice   `gorm:"type:text" json:"allowed_channels"`
	Status          int        `gorm:"default:1" json:"status"`
	ExpiredAt       *time.Time `gorm:"index"     json:"expired_at"`
}

func (t *Token) IsActive() bool {
	if t.Status != 1 {
		return false
	}
	if t.ExpiredAt != nil && t.ExpiredAt.Before(time.Now()) {
		return false
	}
	return true
}

func (t *Token) IsMonthlyQuotaExceeded() bool {
	if t.QuotaMonthly <= 0 {
		return false
	}
	return t.UsedCalls >= t.QuotaMonthly
}

func (t *Token) CanUseChannel(channelID uint) bool {
	if len(t.AllowedChannels) == 0 {
		return true
	}
	for _, id := range t.AllowedChannels {
		if id == channelID {
			return true
		}
	}
	return false
}
