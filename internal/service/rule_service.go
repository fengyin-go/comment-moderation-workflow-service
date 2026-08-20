package service

import (
	"sort"
	"time"

	"commentmod/internal/model"
	"commentmod/pkg/idgen"
)

func (s *Service) CreateRule(r model.Rule) (*model.Rule, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	r.ID = idgen.Hex()
	now := time.Now()
	r.CreatedAt = now
	r.UpdatedAt = now
	if err := s.store.CreateRule(&r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Service) GetRule(id string) (*model.Rule, error) {
	return s.store.GetRule(id)
}

func (s *Service) ListRules() ([]*model.Rule, error) {
	all := s.store.ListRules()
	sort.Slice(all, func(i, j int) bool {
		if all[i].Priority != all[j].Priority {
			return all[i].Priority > all[j].Priority
		}
		return all[i].CreatedAt.Before(all[j].CreatedAt)
	})
	return all, nil
}

func (s *Service) UpdateRule(id string, r model.Rule) (*model.Rule, error) {
	exist, err := s.store.GetRule(id)
	if err != nil {
		return nil, err
	}
	exist.Name = r.Name
	exist.Type = r.Type
	exist.Pattern = r.Pattern
	exist.Action = r.Action
	exist.Priority = r.Priority
	exist.Enabled = r.Enabled
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateRule(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteRule(id string) error {
	return s.store.DeleteRule(id)
}

// matchRules 按优先级依次匹配规则，返回命中的规则（nil 表示全部通过）。
func (s *Service) matchRules(text string) *model.Rule {
	rules, _ := s.ListRules()
	for _, r := range rules {
		if r.Match(text) {
			return r
		}
	}
	return nil
}
