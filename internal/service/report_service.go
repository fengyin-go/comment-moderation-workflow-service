package service

import (
	"sort"
	"time"

	"commentmod/internal/model"
	"commentmod/pkg/idgen"
)

func (s *Service) CreateReport(r model.Report) (*model.Report, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetComment(r.CommentID); err != nil {
		return nil, err
	}
	r.ID = idgen.Hex()
	now := time.Now()
	r.CreatedAt = now
	r.UpdatedAt = now
	if err := s.store.CreateReport(&r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Service) GetReport(id string) (*model.Report, error) {
	return s.store.GetReport(id)
}

func (s *Service) ListReports(filter model.ReportFilter, page, size int) ([]*model.Report, int, error) {
	all := s.store.ListReports()
	matched := make([]*model.Report, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	return paginate(matched, page, size)
}

// ResolveReport 处理举报：核实违规，将举报置为 resolved。
func (s *Service) ResolveReport(id string) (*model.Report, error) {
	return s.transitionReport(id, model.ReportResolved)
}

// DismissReport 驳回举报：未违规，将举报置为 dismissed。
func (s *Service) DismissReport(id string) (*model.Report, error) {
	return s.transitionReport(id, model.ReportDismissed)
}

func (s *Service) transitionReport(id, target string) (*model.Report, error) {
	r, err := s.store.GetReport(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionReport(r.Status, target) {
		return nil, model.NewValidationError("status", "非法举报状态流转")
	}
	r.Status = target
	r.UpdatedAt = time.Now()
	if err := s.store.UpdateReport(r); err != nil {
		return nil, err
	}
	return r, nil
}
