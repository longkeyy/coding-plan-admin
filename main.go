package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"net/http"

	channelapp "github.com/longkeyy/coding-plan-admin/internal/application/channel"
	proxyapp "github.com/longkeyy/coding-plan-admin/internal/application/proxy"
	statsapp "github.com/longkeyy/coding-plan-admin/internal/application/stats"
	tokenapp "github.com/longkeyy/coding-plan-admin/internal/application/token"
	"github.com/longkeyy/coding-plan-admin/internal/domain/user"
	"github.com/longkeyy/coding-plan-admin/internal/infrastructure/config"
	"github.com/longkeyy/coding-plan-admin/internal/infrastructure/db"
	"github.com/longkeyy/coding-plan-admin/internal/infrastructure/repo"
	httphandler "github.com/longkeyy/coding-plan-admin/internal/interfaces/http"
	"golang.org/x/crypto/bcrypt"
)

//go:embed web
var webFS embed.FS

func main() {
	config.Load()

	db.Init(config.C.Database.Path)

	// Initialize repositories
	userRepo := repo.NewUserRepository(db.DB)
	channelRepo := repo.NewChannelRepository(db.DB)
	tokenRepo := repo.NewTokenRepository(db.DB)
	usageRepo := repo.NewUsageRepository(db.DB)

	// Initialize application services
	channelSvc := channelapp.NewService(channelRepo, config.C.Auth.EncryptionKey)
	tokenSvc := tokenapp.NewService(tokenRepo)
	statsSvc := statsapp.NewService(usageRepo)
	proxySvc := proxyapp.NewService(channelRepo, tokenRepo, usageRepo, channelSvc)

	// Seed admin user if not exists
	seedAdmin(userRepo, config.C.Auth.AdminUsername, config.C.Auth.AdminPassword)

	// Setup router
	router := httphandler.NewRouter(
		config.C.Auth.JWTSecret,
		userRepo,
		channelRepo,
		channelSvc,
		tokenSvc,
		statsSvc,
		proxySvc,
		webFS,
	)

	addr := fmt.Sprintf(":%s", config.C.Server.Port)
	log.Printf("Coding Plan Admin starting on %s", addr)
	log.Printf("Admin UI: http://localhost%s/ui/", addr)
	log.Printf("API Proxy: http://localhost%s/v1/", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func seedAdmin(userRepo user.Repository, username, password string) {
	ctx := context.Background()
	existing, err := userRepo.FindByUsername(ctx, username)
	if err != nil {
		log.Printf("warn: check admin user: %v", err)
		return
	}
	if existing != nil {
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("warn: hash admin password: %v", err)
		return
	}

	admin := &user.User{
		Username: username,
		Password: string(hash),
		Role:     user.RoleAdmin,
		Status:   1,
	}
	if err := userRepo.Save(ctx, admin); err != nil {
		log.Printf("warn: seed admin: %v", err)
		return
	}
	log.Printf("admin user '%s' created", username)
}
