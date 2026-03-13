package stats

import (
	"context"

	"github.com/longkeyy/coding-plan-admin/internal/domain/usage"
)

type Service struct {
	repo usage.Repository
}

func NewService(repo usage.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Overview(ctx context.Context) (*usage.OverviewStats, error) {
	return s.repo.Overview(ctx)
}

func (s *Service) ByChannel(ctx context.Context) ([]*usage.ChannelStats, error) {
	return s.repo.ByChannel(ctx)
}

func (s *Service) ByToken(ctx context.Context) ([]*usage.TokenStats, error) {
	return s.repo.ByToken(ctx)
}

func (s *Service) Logs(ctx context.Context, opts usage.ListOptions) ([]*usage.Log, int64, error) {
	return s.repo.List(ctx, opts)
}
