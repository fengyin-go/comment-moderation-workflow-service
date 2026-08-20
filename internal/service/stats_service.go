package service

import (
	"commentmod/internal/model"
)

// ContentStat 单个内容的评论统计。
type ContentStat struct {
	ContentID string `json:"content_id"`
	Title     string `json:"title"`
	Total     int    `json:"total"`
	Approved  int    `json:"approved"`
	Pending   int    `json:"pending"`
	Rejected  int    `json:"rejected"`
}

// Stats 全局审核统计。
type Stats struct {
	Contents         int           `json:"contents"`
	Comments         CommentCounts `json:"comments"`
	ApprovalRate     float64       `json:"approval_rate"`
	Reports          ReportCounts  `json:"reports"`
	EnabledRules     int           `json:"enabled_rules"`
	PerContent       []ContentStat `json:"per_content"`
}

// CommentCounts 评论各状态计数。
type CommentCounts struct {
	Total    int `json:"total"`
	Approved int `json:"approved"`
	Pending  int `json:"pending"`
	Rejected int `json:"rejected"`
}

// ReportCounts 举报各状态计数。
type ReportCounts struct {
	Total     int `json:"total"`
	Pending   int `json:"pending"`
	Resolved  int `json:"resolved"`
	Dismissed int `json:"dismissed"`
}

// GetStats 汇总全局审核统计报表。
func (s *Service) GetStats() (*Stats, error) {
	stats := &Stats{}

	contents := s.store.ListContents()
	stats.Contents = len(contents)
	titleByID := make(map[string]string, len(contents))
	for _, c := range contents {
		titleByID[c.ID] = c.Title
	}

	perContent := make(map[string]*ContentStat)
	for _, c := range s.store.ListComments() {
		stats.Comments.Total++
		switch c.Status {
		case model.CommentApproved:
			stats.Comments.Approved++
		case model.CommentPending:
			stats.Comments.Pending++
		case model.CommentRejected:
			stats.Comments.Rejected++
		}
		cs, ok := perContent[c.ContentID]
		if !ok {
			cs = &ContentStat{ContentID: c.ContentID, Title: titleByID[c.ContentID]}
			perContent[c.ContentID] = cs
		}
		cs.Total++
		switch c.Status {
		case model.CommentApproved:
			cs.Approved++
		case model.CommentPending:
			cs.Pending++
		case model.CommentRejected:
			cs.Rejected++
		}
	}

	stats.PerContent = make([]ContentStat, 0, len(perContent))
	for _, cs := range perContent {
		stats.PerContent = append(stats.PerContent, *cs)
	}

	decided := stats.Comments.Approved + stats.Comments.Rejected
	if decided > 0 {
		stats.ApprovalRate = float64(stats.Comments.Approved) / float64(decided)
	}

	for _, r := range s.store.ListReports() {
		stats.Reports.Total++
		switch r.Status {
		case model.ReportPending:
			stats.Reports.Pending++
		case model.ReportResolved:
			stats.Reports.Resolved++
		case model.ReportDismissed:
			stats.Reports.Dismissed++
		}
	}

	for _, r := range s.store.ListRules() {
		if r.Enabled {
			stats.EnabledRules++
		}
	}
	return stats, nil
}
