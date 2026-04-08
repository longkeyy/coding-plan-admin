package db

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/longkeyy/coding-plan-admin/internal/domain/channel"
	"github.com/longkeyy/coding-plan-admin/internal/domain/token"
	"github.com/longkeyy/coding-plan-admin/internal/domain/usage"
	"github.com/longkeyy/coding-plan-admin/internal/domain/user"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init(dsn string) {
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
		},
	)

	dialector, displayDSN, err := dialectorFromDSN(dsn)
	if err != nil {
		log.Fatalf("invalid database dsn: %v", err)
	}

	DB, err = gorm.Open(dialector, &gorm.Config{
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

	log.Printf("database initialized with %s", displayDSN)
}

func dialectorFromDSN(dsn string) (gorm.Dialector, string, error) {
	trimmed := strings.TrimSpace(dsn)
	if trimmed == "" {
		return nil, "", fmt.Errorf("dsn is empty")
	}

	lower := strings.ToLower(trimmed)
	switch {
	case strings.HasPrefix(lower, "sqlite://"):
		sqliteDSN := trimmed[len("sqlite://"):]
		if sqliteDSN == "" {
			return nil, "", fmt.Errorf("sqlite dsn must include a path, for example sqlite://coding-plan.db")
		}
		return sqlite.Open(sqliteDSN), "sqlite://" + sqliteDSN, nil
	case strings.HasPrefix(lower, "postgres://"), strings.HasPrefix(lower, "postgresql://"):
		return postgres.Open(trimmed), redactURLSecret(trimmed), nil
	default:
		return nil, "", fmt.Errorf("unsupported dsn scheme, use sqlite:// or postgres://")
	}
}

func redactURLSecret(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.User == nil {
		return raw
	}

	username := parsed.User.Username()
	if username == "" {
		return raw
	}

	redactedUser := username
	if _, ok := parsed.User.Password(); ok {
		redactedUser += ":******"
	}

	parsed.User = nil
	base := parsed.String()
	prefix := parsed.Scheme + "://"
	return prefix + redactedUser + "@" + strings.TrimPrefix(base, prefix)
}
