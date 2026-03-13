package channel

import "context"

type Repository interface {
	FindByID(ctx context.Context, id uint) (*Channel, error)
	List(ctx context.Context) ([]*Channel, error)
	ListEnabled(ctx context.Context) ([]*Channel, error)
	Save(ctx context.Context, ch *Channel) error
	Delete(ctx context.Context, id uint) error
	IncrStats(ctx context.Context, id uint, calls, inputTok, outputTok int64) error
}
