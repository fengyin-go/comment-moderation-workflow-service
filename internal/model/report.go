package model

import (
	"strings"
	"time"
)

const (
	ReportPending   = "pending"
	ReportResolved  = "resolved"
	ReportDismissed = "dismissed"
)

// reportTransitions 举报状态机：pending 可流转到 resolved/dismissed。
var reportTransitions = map[string]map[string]bool{
	ReportPending: {ReportResolved: true, ReportDismissed: true},
}

func CanTransitionReport(from, to string) bool {
	if m, ok := reportTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Report 用户对评论的举报。
type Report struct {
	ID         string    `json:"id"`
	CommentID  string    `json:"comment_id"`
	ReporterID string    `json:"reporter_id"`
	Reason     string    `json:"reason"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (r *Report) Validate() error {
	r.CommentID = strings.TrimSpace(r.CommentID)
	r.ReporterID = strings.TrimSpace(r.ReporterID)
	r.Reason = strings.TrimSpace(r.Reason)
	if r.CommentID == "" {
		return NewValidationError("comment_id", "评论 ID 不能为空")
	}
	if r.ReporterID == "" {
		return NewValidationError("reporter_id", "举报人 ID 不能为空")
	}
	if r.Reason == "" {
		return NewValidationError("reason", "举报理由不能为空")
	}
	if r.Status == "" {
		r.Status = ReportPending
	}
	if r.Status != ReportPending && r.Status != ReportResolved && r.Status != ReportDismissed {
		return NewValidationError("status", "举报状态不合法")
	}
	return nil
}

// ReportFilter 举报列表筛选条件。
type ReportFilter struct {
	Status string
}

func (f ReportFilter) Match(r *Report) bool {
	if f.Status != "" && r.Status != f.Status {
		return false
	}
	return true
}
