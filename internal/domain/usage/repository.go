package usage

import "context"

type ListOptions struct {
	TokenID   uint
	ChannelID uint
	Page      int
	PageSize  int
}

type OverviewStats struct {
	TotalCalls      int64 `json:"total_calls"`
	TotalInputToks  int64 `json:"total_input_toks"`
	TotalOutputToks int64 `json:"total_output_toks"`
}

type ChannelStats struct {
	ChannelID       uint  `json:"channel_id"`
	TotalCalls      int64 `json:"total_calls"`
	TotalInputToks  int64 `json:"total_input_toks"`
	TotalOutputToks int64 `json:"total_output_toks"`
}

type TokenStats struct {
	TokenID         uint  `json:"token_id"`
	TotalCalls      int64 `json:"total_calls"`
	TotalInputToks  int64 `json:"total_input_toks"`
	TotalOutputToks int64 `json:"total_output_toks"`
}

type Repository interface {
	Save(ctx context.Context, log *Log) error
	List(ctx context.Context, opts ListOptions) ([]*Log, int64, error)
	Overview(ctx context.Context) (*OverviewStats, error)
	ByChannel(ctx context.Context) ([]*ChannelStats, error)
	ByToken(ctx context.Context) ([]*TokenStats, error)
}
