package store

import (
	"commentmod/internal/model"
	"context"
)

type RequestContextStore struct{}

func (s *RequestContextStore) Context(req model.ContextRequest) context.Context {
	return req.Context
}
