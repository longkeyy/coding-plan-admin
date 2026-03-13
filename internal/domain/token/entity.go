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
	ID        uint      `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Name string `gorm:"not null;size:128"`
	Key  string `gorm:"uniqueIndex;not null;size:64"` // "sk-cp" prefix

	// Quota limits (0 = unlimited)
	QuotaRPM     int   `gorm:"default:0"` // requests per minute
	QuotaMonthly int64 `gorm:"default:0"` // monthly call count limit

	// Usage stats (denormalized)
	UsedCalls      int64 `gorm:"default:0"`
	UsedInputTok   int64 `gorm:"default:0"`
	UsedOutputTok  int64 `gorm:"default:0"`

	// Access control
	AllowedChannels IntSlice   `gorm:"type:text"` // empty = allow all
	Status          int        `gorm:"default:1"` // 1=active 0=disabled
	ExpiredAt       *time.Time `gorm:"index"`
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
