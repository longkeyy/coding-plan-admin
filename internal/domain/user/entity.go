package user

import "time"

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleViewer Role = "viewer"
)

type User struct {
	ID        uint      `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Username  string `gorm:"uniqueIndex;not null;size:64"`
	Password  string `gorm:"not null"`
	Role      Role   `gorm:"default:'viewer'"`
	Status    int    `gorm:"default:1"` // 1=active 0=disabled
}

func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

func (u *User) IsActive() bool {
	return u.Status == 1
}
