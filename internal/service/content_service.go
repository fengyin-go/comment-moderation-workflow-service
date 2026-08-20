package service

import (
	"sort"
	"time"

	"commentmod/internal/model"
	"commentmod/pkg/idgen"
)

func (s *Service) CreateContent(c model.Content) (*model.Content, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	c.ID = idgen.Hex()
	now := time.Now()
	c.CreatedAt = now
	c.UpdatedAt = now
	if err := s.store.CreateContent(&c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Service) GetContent(id string) (*model.Content, error) {
	return s.store.GetContent(id)
}

func (s *Service) ListContents(filter model.ContentFilter, page, size int) ([]*model.Content, int, error) {
	all := s.store.ListContents()
	matched := make([]*model.Content, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	return paginate(matched, page, size)
}

func (s *Service) UpdateContent(id string, c model.Content) (*model.Content, error) {
	exist, err := s.store.GetContent(id)
	if err != nil {
		return nil, err
	}
	exist.Title = c.Title
	exist.Body = c.Body
	if c.Status != "" {
		exist.Status = c.Status
	}
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateContent(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteContent(id string) error {
	return s.store.DeleteContent(id)
}

// PublishContent 将草稿/归档内容发布上线。
func (s *Service) PublishContent(id string) (*model.Content, error) {
	return s.transitionContent(id, model.ContentPublished)
}

// ArchiveContent 将已发布内容归档下线。
func (s *Service) ArchiveContent(id string) (*model.Content, error) {
	return s.transitionContent(id, model.ContentArchived)
}

// contentTransitions 内容状态机：draft/published 可发布，published 可归档，archived 可重新发布。
var contentTransitions = map[string]map[string]bool{
	model.ContentDraft:     {model.ContentPublished: true},
	model.ContentPublished: {model.ContentArchived: true},
	model.ContentArchived:  {model.ContentPublished: true},
}

func (s *Service) transitionContent(id, target string) (*model.Content, error) {
	c, err := s.store.GetContent(id)
	if err != nil {
		return nil, err
	}
	if m, ok := contentTransitions[c.Status]; !ok || !m[target] {
		return nil, model.NewValidationError("status", "非法内容状态流转")
	}
	c.Status = target
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateContent(c); err != nil {
		return nil, err
	}
	return c, nil
}
