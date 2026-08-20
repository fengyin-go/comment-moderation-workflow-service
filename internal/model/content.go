package model

import (
	"strings"
	"time"
)

const (
	ContentDraft     = "draft"
	ContentPublished = "published"
	ContentArchived  = "archived"
)

// Content 被评论的内容主体（如文章）。
type Content struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Body         string    `json:"body"`
	AuthorID     string    `json:"author_id"`
	Status       string    `json:"status"`
	CommentCount int       `json:"comment_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (c *Content) Validate() error {
	c.Title = strings.TrimSpace(c.Title)
	c.AuthorID = strings.TrimSpace(c.AuthorID)
	if c.Title == "" {
		return NewValidationError("title", "标题不能为空")
	}
	if c.AuthorID == "" {
		return NewValidationError("author_id", "作者 ID 不能为空")
	}
	if c.Status == "" {
		c.Status = ContentDraft
	}
	if c.Status != ContentDraft && c.Status != ContentPublished && c.Status != ContentArchived {
		return NewValidationError("status", "内容状态不合法")
	}
	return nil
}

// ContentFilter 内容列表筛选条件。
type ContentFilter struct {
	Status  string
	Keyword string
}

func (f ContentFilter) Match(c *Content) bool {
	if f.Status != "" && c.Status != f.Status {
		return false
	}
	if k := strings.ToLower(strings.TrimSpace(f.Keyword)); k != "" {
		if !strings.Contains(strings.ToLower(c.Title), k) {
			return false
		}
	}
	return true
}
