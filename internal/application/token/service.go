package token

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/longkeyy/coding-plan-admin/internal/domain/token"
)

type Service struct {
	repo token.Repository
}

func NewService(repo token.Repository) *Service {
	return &Service{repo: repo}
}

type CreateInput struct {
	Name            string
	QuotaRPM        int
	QuotaMonthly    int64
	AllowedChannels []uint
	ExpiredAt       *time.Time
}

func (s *Service) Create(ctx context.Context, in CreateInput) (*token.Token, error) {
	if in.Name == "" {
		return nil, errors.New("name is required")
	}

	key, err := generateKey()
	if err != nil {
		return nil, err
	}

	t := &token.Token{
		Name:            in.Name,
		Key:             key,
		QuotaRPM:        in.QuotaRPM,
		QuotaMonthly:    in.QuotaMonthly,
		AllowedChannels: in.AllowedChannels,
		ExpiredAt:       in.ExpiredAt,
		Status:          1,
	}
	if err := s.repo.Save(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) Update(ctx context.Context, id uint, in CreateInput) (*token.Token, error) {
	t, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, errors.New("token not found")
	}

	t.Name = in.Name
	t.QuotaRPM = in.QuotaRPM
	t.QuotaMonthly = in.QuotaMonthly
	t.AllowedChannels = in.AllowedChannels
	t.ExpiredAt = in.ExpiredAt

	if err := s.repo.Save(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) SetStatus(ctx context.Context, id uint, status int) error {
	t, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if t == nil {
		return errors.New("token not found")
	}
	t.Status = status
	return s.repo.Save(ctx, t)
}

func (s *Service) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]*token.Token, error) {
	return s.repo.List(ctx)
}

func (s *Service) FindByKey(ctx context.Context, key string) (*token.Token, error) {
	return s.repo.FindByKey(ctx, key)
}

func generateKey() (string, error) {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "sk-cp" + hex.EncodeToString(b), nil
}
