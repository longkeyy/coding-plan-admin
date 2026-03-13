package repo

import (
	"context"
	"errors"
	"github.com/longkeyy/coding-plan-admin/internal/domain/token"
	"gorm.io/gorm"
)

type TokenRepository struct {
	db *gorm.DB
}

func NewTokenRepository(db *gorm.DB) token.Repository {
	return &TokenRepository{db: db}
}

func (r *TokenRepository) FindByID(ctx context.Context, id uint) (*token.Token, error) {
	var t token.Token
	if err := r.db.WithContext(ctx).First(&t, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *TokenRepository) FindByKey(ctx context.Context, key string) (*token.Token, error) {
	var t token.Token
	if err := r.db.WithContext(ctx).Where("`key` = ?", key).First(&t).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *TokenRepository) List(ctx context.Context) ([]*token.Token, error) {
	var tokens []*token.Token
	if err := r.db.WithContext(ctx).Order("id DESC").Find(&tokens).Error; err != nil {
		return nil, err
	}
	return tokens, nil
}

func (r *TokenRepository) Save(ctx context.Context, t *token.Token) error {
	return r.db.WithContext(ctx).Save(t).Error
}

func (r *TokenRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&token.Token{}, id).Error
}

func (r *TokenRepository) IncrStats(ctx context.Context, id uint, calls, inputTok, outputTok int64) error {
	return r.db.WithContext(ctx).Model(&token.Token{}).Where("id = ?", id).Updates(map[string]interface{}{
		"used_calls":      gorm.Expr("used_calls + ?", calls),
		"used_input_tok":  gorm.Expr("used_input_tok + ?", inputTok),
		"used_output_tok": gorm.Expr("used_output_tok + ?", outputTok),
	}).Error
}
