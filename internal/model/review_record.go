package model

import (
	"time"
)

const (
	ReviewApprove = "approve"
	ReviewReject  = "reject"
)

// ReviewRecord 人工审核记录。
type ReviewRecord struct {
	ID         string    `json:"id"`
	CommentID  string    `json:"comment_id"`
	ReviewerID string    `json:"reviewer_id"`
	Action     string    `json:"action"`
	Reason     string    `json:"reason"`
	CreatedAt  time.Time `json:"created_at"`
}

// ReviewRecordFilter 审核记录列表筛选条件。
type ReviewRecordFilter struct {
	CommentID string
	Action    string
}

func (f ReviewRecordFilter) Match(r *ReviewRecord) bool {
	if f.CommentID != "" && r.CommentID != f.CommentID {
		return false
	}
	if f.Action != "" && r.Action != f.Action {
		return false
	}
	return true
}
