// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"commentmod/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法。
type Store interface {
	CreateContent(c *model.Content) error
	GetContent(id string) (*model.Content, error)
	ListContents() []*model.Content
	UpdateContent(c *model.Content) error
	DeleteContent(id string) error

	CreateComment(c *model.Comment) error
	GetComment(id string) (*model.Comment, error)
	ListComments() []*model.Comment
	UpdateComment(c *model.Comment) error
	DeleteComment(id string) error

	CreateRule(r *model.Rule) error
	GetRule(id string) (*model.Rule, error)
	ListRules() []*model.Rule
	UpdateRule(r *model.Rule) error
	DeleteRule(id string) error

	CreateReviewRecord(r *model.ReviewRecord) error
	GetReviewRecord(id string) (*model.ReviewRecord, error)
	ListReviewRecords() []*model.ReviewRecord

	CreateReport(r *model.Report) error
	GetReport(id string) (*model.Report, error)
	ListReports() []*model.Report
	UpdateReport(r *model.Report) error
	DeleteReport(id string) error

	CreateVote(v *model.CommentVote) error
	GetVoteByUser(commentID, userID string) (*model.CommentVote, error)
	ListVotes() []*model.CommentVote
	UpdateVote(v *model.CommentVote) error
	DeleteVote(id string) error
}
