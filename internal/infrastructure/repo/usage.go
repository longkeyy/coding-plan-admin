package repo

import (
	"context"
	"github.com/longkeyy/coding-plan-admin/internal/domain/usage"
	"gorm.io/gorm"
)

type UsageRepository struct {
	db *gorm.DB
}

func NewUsageRepository(db *gorm.DB) usage.Repository {
	return &UsageRepository{db: db}
}

func (r *UsageRepository) Save(ctx context.Context, log *usage.Log) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *UsageRepository) List(ctx context.Context, opts usage.ListOptions) ([]*usage.Log, int64, error) {
	q := r.db.WithContext(ctx).Model(&usage.Log{})
	if opts.TokenID > 0 {
		q = q.Where("token_id = ?", opts.TokenID)
	}
	if opts.ChannelID > 0 {
		q = q.Where("channel_id = ?", opts.ChannelID)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := opts.Page
	if page <= 0 {
		page = 1
	}
	size := opts.PageSize
	if size <= 0 {
		size = 20
	}

	var logs []*usage.Log
	if err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&logs).Error; err != nil {
		return nil, 0, err
	}
	return logs, total, nil
}

func (r *UsageRepository) Overview(ctx context.Context) (*usage.OverviewStats, error) {
	var stats usage.OverviewStats
	if err := r.db.WithContext(ctx).Model(&usage.Log{}).
		Select("COUNT(*) as total_calls, COALESCE(SUM(input_tokens),0) as total_input_toks, COALESCE(SUM(output_tokens),0) as total_output_toks").
		Scan(&stats).Error; err != nil {
		return nil, err
	}
	return &stats, nil
}

func (r *UsageRepository) ByChannel(ctx context.Context) ([]*usage.ChannelStats, error) {
	var stats []*usage.ChannelStats
	if err := r.db.WithContext(ctx).Model(&usage.Log{}).
		Select("channel_id, COUNT(*) as total_calls, COALESCE(SUM(input_tokens),0) as total_input_toks, COALESCE(SUM(output_tokens),0) as total_output_toks").
		Group("channel_id").
		Scan(&stats).Error; err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *UsageRepository) ByToken(ctx context.Context) ([]*usage.TokenStats, error) {
	var stats []*usage.TokenStats
	if err := r.db.WithContext(ctx).Model(&usage.Log{}).
		Select("token_id, COUNT(*) as total_calls, COALESCE(SUM(input_tokens),0) as total_input_toks, COALESCE(SUM(output_tokens),0) as total_output_toks").
		Group("token_id").
		Scan(&stats).Error; err != nil {
		return nil, err
	}
	return stats, nil
}
