package token

import "context"

type Repository interface {
	FindByID(ctx context.Context, id uint) (*Token, error)
	FindByKey(ctx context.Context, key string) (*Token, error)
	List(ctx context.Context) ([]*Token, error)
	Save(ctx context.Context, t *Token) error
	Delete(ctx context.Context, id uint) error
	IncrStats(ctx context.Context, id uint, calls, inputTok, outputTok int64) error
}
