package model

import (
	"time"
)

// 点赞值：1 点赞，-1 点踩。
const (
	VoteUp   = 1
	VoteDown = -1
)

// CommentVote 用户对评论的点赞/点踩，同一用户对同一评论最多一条记录。
type CommentVote struct {
	ID        string    `json:"id"`
	CommentID string    `json:"comment_id"`
	UserID    string    `json:"user_id"`
	Value     int       `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (v *CommentVote) Validate() error {
	if v.CommentID == "" {
		return NewValidationError("comment_id", "评论 ID 不能为空")
	}
	if v.UserID == "" {
		return NewValidationError("user_id", "用户 ID 不能为空")
	}
	if v.Value != VoteUp && v.Value != VoteDown {
		return NewValidationError("value", "点赞值必须是 1 或 -1")
	}
	return nil
}
