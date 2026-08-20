package service

import (
	"sort"
	"time"

	"commentmod/internal/model"
	"commentmod/pkg/idgen"
)

// Vote 点赞或点踩一条评论。同一用户重复操作会更新其投票值。
func (s *Service) Vote(commentID, userID string, value int) (*model.CommentVote, error) {
	if value != model.VoteUp && value != model.VoteDown {
		return nil, model.NewValidationError("value", "点赞值必须是 1 或 -1")
	}
	if userID == "" {
		return nil, model.NewValidationError("user_id", "用户 ID 不能为空")
	}
	if _, err := s.store.GetComment(commentID); err != nil {
		return nil, err
	}

	exist, err := s.store.GetVoteByUser(commentID, userID)
	if err == nil {
		// 已投过票：更新值
		exist.Value = value
		exist.UpdatedAt = time.Now()
		if err := s.store.UpdateVote(exist); err != nil {
			return nil, err
		}
		return exist, nil
	}

	v := &model.CommentVote{
		ID:        idgen.Hex(),
		CommentID: commentID,
		UserID:    userID,
		Value:     value,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.store.CreateVote(v); err != nil {
		return nil, err
	}
	return v, nil
}

// Unvote 取消点赞/点踩。
func (s *Service) Unvote(commentID, userID string) error {
	v, err := s.store.GetVoteByUser(commentID, userID)
	if err != nil {
		return err
	}
	return s.store.DeleteVote(v.ID)
}

// VoteSummary 某条评论的点赞汇总。
type VoteSummary struct {
	CommentID string `json:"comment_id"`
	Up        int    `json:"up"`
	Down      int    `json:"down"`
	Net       int    `json:"net"`
}

// GetVoteSummary 计算某条评论的点赞/点踩汇总。
func (s *Service) GetVoteSummary(commentID string) (*VoteSummary, error) {
	if _, err := s.store.GetComment(commentID); err != nil {
		return nil, err
	}
	sum := &VoteSummary{CommentID: commentID}
	for _, v := range s.store.ListVotes() {
		if v.CommentID != commentID {
			continue
		}
		if v.Value == model.VoteUp {
			sum.Up++
		} else if v.Value == model.VoteDown {
			sum.Down++
		}
	}
	sum.Net = sum.Up - sum.Down
	return sum, nil
}

// ListCommentVotes 列出某条评论的全部投票记录。
func (s *Service) ListCommentVotes(commentID string) ([]*model.CommentVote, error) {
	if _, err := s.store.GetComment(commentID); err != nil {
		return nil, err
	}
	var out []*model.CommentVote
	for _, v := range s.store.ListVotes() {
		if v.CommentID == commentID {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}
