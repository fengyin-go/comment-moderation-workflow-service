package model

import "context"

type ContextRequest struct {
	ID                string
	Context           context.Context
	DownstreamContext context.Context
}

func NewContextRequest(ctx context.Context, id string) ContextRequest {
	return ContextRequest{ID: id, Context: ctx, DownstreamContext: context.Background()}
}
