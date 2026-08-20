package store

import (
	"commentmod/internal/model"
	"context"
)

type RequestContextStore struct{ first context.Context }

func (s *RequestContextStore) Context(req model.ContextRequest) context.Context {
	if s.first == nil {
		s.first = req.Context
	}
	return s.first
}
