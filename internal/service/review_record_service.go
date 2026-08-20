package service

import (
	"sort"

	"commentmod/internal/model"
)

func (s *Service) ListReviewRecords(filter model.ReviewRecordFilter, page, size int) ([]*model.ReviewRecord, int, error) {
	all := s.store.ListReviewRecords()
	matched := make([]*model.ReviewRecord, 0, len(all))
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
