package service

import (
	"sort"
	"time"

	"commentmod/internal/model"
	"commentmod/pkg/idgen"
)

// CreateComment 创建评论并执行自动审核：
// 命中 block 规则 -> rejected；命中 flag 规则 -> pending；否则 approved。
func (s *Service) CreateComment(c model.Comment) (*model.Comment, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	content, err := s.store.GetContent(c.ContentID)
	if err != nil {
		return nil, err
	}
	if c.ParentID != "" {
		if _, err := s.store.GetComment(c.ParentID); err != nil {
			return nil, model.NewValidationError("parent_id", "父评论不存在")
		}
	}

	c.ID = idgen.Hex()
	now := time.Now()
	c.CreatedAt = now
	c.UpdatedAt = now

	if rule := s.matchRules(c.Body); rule != nil {
		if rule.Action == model.RuleActionBlock {
			c.Status = model.CommentRejected
			c.ReviewReason = "命中规则: " + rule.Name
		} else {
			c.Status = model.CommentPending
			c.ReviewReason = "命中规则: " + rule.Name
		}
	} else {
		c.Status = model.CommentApproved
	}

	if err := s.store.CreateComment(&c); err != nil {
		return nil, err
	}
	if c.Status == model.CommentApproved {
		s.incrementCommentCount(content.ID, 1)
	}
	return &c, nil
}

func (s *Service) GetComment(id string) (*model.Comment, error) {
	return s.store.GetComment(id)
}

func (s *Service) ListComments(filter model.CommentFilter, page, size int) ([]*model.Comment, int, error) {
	all := s.store.ListComments()
	matched := make([]*model.Comment, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	return paginate(matched, page, size)
}

// ReviewComment 人工审核一条 pending 评论，记录审核记录并联动内容计数。
func (s *Service) ReviewComment(commentID, reviewerID, action, reason string) (*model.Comment, error) {
	if action != model.ReviewApprove && action != model.ReviewReject {
		return nil, model.NewValidationError("action", "审核动作必须是 approve 或 reject")
	}
	if reviewerID == "" {
		return nil, model.NewValidationError("reviewer_id", "审核人 ID 不能为空")
	}
	c, err := s.store.GetComment(commentID)
	if err != nil {
		return nil, err
	}
	if c.Status != model.CommentPending {
		return nil, model.NewValidationError("status", "只有 pending 状态的评论可人工审核")
	}

	target := model.CommentApproved
	if action == model.ReviewReject {
		target = model.CommentRejected
	}
	if !model.CanTransitionComment(c.Status, target) {
		return nil, model.NewValidationError("status", "非法状态流转")
	}

	c.Status = target
	c.ReviewReason = reason
	c.UpdatedAt = time.Now()
	if err := s.store.UpdateComment(c); err != nil {
		return nil, err
	}

	record := &model.ReviewRecord{
		ID:         idgen.Hex(),
		CommentID:  commentID,
		ReviewerID: reviewerID,
		Action:     action,
		Reason:     reason,
		CreatedAt:  time.Now(),
	}
	if err := s.store.CreateReviewRecord(record); err != nil {
		return nil, err
	}
	if action == model.ReviewApprove {
		s.incrementCommentCount(c.ContentID, 1)
	}
	return c, nil
}

// BatchReview 批量审核，返回成功与失败计数。
func (s *Service) BatchReview(commentIDs []string, reviewerID, action, reason string) (int, int, error) {
	if len(commentIDs) == 0 {
		return 0, 0, model.NewValidationError("ids", "待审核评论列表不能为空")
	}
	success, failed := 0, 0
	for _, id := range commentIDs {
		if _, err := s.ReviewComment(id, reviewerID, action, reason); err != nil {
			failed++
		} else {
			success++
		}
	}
	return success, failed, nil
}

// DeleteComment 删除一条评论，若为已通过评论则联动内容计数减一。
func (s *Service) DeleteComment(id string) error {
	c, err := s.store.GetComment(id)
	if err != nil {
		return err
	}
	if c.Status == model.CommentApproved {
		s.incrementCommentCount(c.ContentID, -1)
	}
	return s.store.DeleteComment(id)
}

// ListReplies 列出某条评论的全部直接回复。
func (s *Service) ListReplies(parentID string) ([]*model.Comment, error) {
	if _, err := s.store.GetComment(parentID); err != nil {
		return nil, err
	}
	var out []*model.Comment
	for _, c := range s.store.ListComments() {
		if c.ParentID == parentID {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

// incrementCommentCount 原子地调整内容的评论计数。
func (s *Service) incrementCommentCount(contentID string, delta int) {
	content, err := s.store.GetContent(contentID)
	if err != nil {
		return
	}
	content.CommentCount += delta
	if content.CommentCount < 0 {
		content.CommentCount = 0
	}
	content.UpdatedAt = time.Now()
	_ = s.store.UpdateContent(content)
}
