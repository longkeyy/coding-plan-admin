package repo

import (
	"context"
	"errors"
	"github.com/longkeyy/coding-plan-admin/internal/domain/channel"
	"gorm.io/gorm"
)

type ChannelRepository struct {
	db *gorm.DB
}

func NewChannelRepository(db *gorm.DB) channel.Repository {
	return &ChannelRepository{db: db}
}

func (r *ChannelRepository) FindByID(ctx context.Context, id uint) (*channel.Channel, error) {
	var ch channel.Channel
	if err := r.db.WithContext(ctx).First(&ch, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &ch, nil
}

func (r *ChannelRepository) List(ctx context.Context) ([]*channel.Channel, error) {
	var channels []*channel.Channel
	if err := r.db.WithContext(ctx).Order("priority DESC, id ASC").Find(&channels).Error; err != nil {
		return nil, err
	}
	return channels, nil
}

func (r *ChannelRepository) ListEnabled(ctx context.Context) ([]*channel.Channel, error) {
	var channels []*channel.Channel
	if err := r.db.WithContext(ctx).Where("status = 1").Order("priority DESC, weight DESC").Find(&channels).Error; err != nil {
		return nil, err
	}
	return channels, nil
}

func (r *ChannelRepository) Save(ctx context.Context, ch *channel.Channel) error {
	return r.db.WithContext(ctx).Save(ch).Error
}

func (r *ChannelRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&channel.Channel{}, id).Error
}

func (r *ChannelRepository) IncrStats(ctx context.Context, id uint, calls, inputTok, outputTok int64) error {
	return r.db.WithContext(ctx).Model(&channel.Channel{}).Where("id = ?", id).Updates(map[string]interface{}{
		"total_calls":      gorm.Expr("total_calls + ?", calls),
		"total_input_tok":  gorm.Expr("total_input_tok + ?", inputTok),
		"total_output_tok": gorm.Expr("total_output_tok + ?", outputTok),
	}).Error
}
