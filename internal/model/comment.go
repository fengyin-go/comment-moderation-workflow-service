package model

import (
	"strings"
	"time"
)

const (
	CommentPending  = "pending"
	CommentApproved = "approved"
	CommentRejected = "rejected"
)

// commentTransitions 评论状态机：pending 可流转到 approved/rejected。
var commentTransitions = map[string]map[string]bool{
	CommentPending: {CommentApproved: true, CommentRejected: true},
}

func CanTransitionComment(from, to string) bool {
	if m, ok := commentTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Comment 一条评论，支持通过 ParentID 形成回复链。
type Comment struct {
	ID           string    `json:"id"`
	ContentID    string    `json:"content_id"`
	ParentID     string    `json:"parent_id"`
	AuthorID     string    `json:"author_id"`
	Body         string    `json:"body"`
	Status       string    `json:"status"`
	ReviewReason string    `json:"review_reason"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (c *Comment) Validate() error {
	c.ContentID = strings.TrimSpace(c.ContentID)
	c.AuthorID = strings.TrimSpace(c.AuthorID)
	c.Body = strings.TrimSpace(c.Body)
	if c.ContentID == "" {
		return NewValidationError("content_id", "内容 ID 不能为空")
	}
	if c.AuthorID == "" {
		return NewValidationError("author_id", "作者 ID 不能为空")
	}
	if c.Body == "" {
		return NewValidationError("body", "评论内容不能为空")
	}
	if c.Status == "" {
		c.Status = CommentPending
	}
	if c.Status != CommentPending && c.Status != CommentApproved && c.Status != CommentRejected {
		return NewValidationError("status", "评论状态不合法")
	}
	return nil
}

// CommentFilter 评论列表筛选条件。
type CommentFilter struct {
	ContentID string
	Status    string
	AuthorID  string
	Keyword   string
}

func (f CommentFilter) Match(c *Comment) bool {
	if f.ContentID != "" && c.ContentID != f.ContentID {
		return false
	}
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if f.AuthorID != "" && c.AuthorID != f.AuthorID {
		return false
	}
	if k := strings.ToLower(strings.TrimSpace(f.Keyword)); k != "" {
		if !strings.Contains(strings.ToLower(c.Body), k) {
			return false
		}
	}
	return true
}
