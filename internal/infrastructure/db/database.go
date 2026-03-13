package db

import (
	"github.com/longkeyy/coding-plan-admin/internal/domain/channel"
	"github.com/longkeyy/coding-plan-admin/internal/domain/token"
	"github.com/longkeyy/coding-plan-admin/internal/domain/usage"
	"github.com/longkeyy/coding-plan-admin/internal/domain/user"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"time"
)

var DB *gorm.DB

func Init(dbPath string) {
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
		},
	)

	var err error
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}

	if err := DB.AutoMigrate(
		&user.User{},
		&channel.Channel{},
		&token.Token{},
		&usage.Log{},
	); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	log.Printf("database initialized at %s", dbPath)
}
