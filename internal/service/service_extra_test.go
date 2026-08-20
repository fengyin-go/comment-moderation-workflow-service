package service

import (
	"testing"

	"commentmod/internal/model"
)

func TestVoteAndSummary(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章V")
	cm, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "正常"})

	// 点赞
	v, err := s.Vote(cm.ID, "u4", model.VoteUp)
	if err != nil {
		t.Fatalf("vote: %v", err)
	}
	if v.Value != model.VoteUp {
		t.Fatalf("vote value = %d", v.Value)
	}
	// 点踩
	if _, err := s.Vote(cm.ID, "u5", model.VoteDown); err != nil {
		t.Fatalf("vote down: %v", err)
	}
	// 汇总
	sum, err := s.GetVoteSummary(cm.ID)
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if sum.Up != 1 || sum.Down != 1 || sum.Net != 0 {
		t.Fatalf("summary = %+v", sum)
	}
	// 同用户改票
	if _, err := s.Vote(cm.ID, "u4", model.VoteDown); err != nil {
		t.Fatalf("revote: %v", err)
	}
	sum, _ = s.GetVoteSummary(cm.ID)
	if sum.Up != 0 || sum.Down != 2 || sum.Net != -2 {
		t.Fatalf("after revote summary = %+v", sum)
	}
	// 取消投票
	if err := s.Unvote(cm.ID, "u4"); err != nil {
		t.Fatalf("unvote: %v", err)
	}
	sum, _ = s.GetVoteSummary(cm.ID)
	if sum.Down != 1 || sum.Net != -1 {
		t.Fatalf("after unvote summary = %+v", sum)
	}
}

func TestVoteInvalidValue(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章W")
	cm, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "正常"})
	if _, err := s.Vote(cm.ID, "u4", 0); err == nil {
		t.Fatal("expect error for invalid value")
	}
	if _, err := s.Vote("nope", "u4", model.VoteUp); err == nil {
		t.Fatal("expect error for missing comment")
	}
	if _, err := s.Vote(cm.ID, "", model.VoteUp); err == nil {
		t.Fatal("expect error for empty user")
	}
}

func TestDeleteCommentLinkage(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章X")
	cm, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "正常"}) // approved

	content, _ := s.GetContent(c.ID)
	if content.CommentCount != 1 {
		t.Fatalf("comment count = %d, want 1", content.CommentCount)
	}
	if err := s.DeleteComment(cm.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	content, _ = s.GetContent(c.ID)
	if content.CommentCount != 0 {
		t.Fatalf("comment count = %d, want 0 after delete", content.CommentCount)
	}
	if _, err := s.GetComment(cm.ID); err == nil {
		t.Fatal("comment should be deleted")
	}
}

func TestListReplies(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章Y")
	parent, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "主评论"})

	if _, err := s.CreateComment(model.Comment{ContentID: c.ID, ParentID: parent.ID, AuthorID: "u3", Body: "回复1"}); err != nil {
		t.Fatalf("reply1: %v", err)
	}
	if _, err := s.CreateComment(model.Comment{ContentID: c.ID, ParentID: parent.ID, AuthorID: "u4", Body: "回复2"}); err != nil {
		t.Fatalf("reply2: %v", err)
	}
	replies, err := s.ListReplies(parent.ID)
	if err != nil {
		t.Fatalf("list replies: %v", err)
	}
	if len(replies) != 2 {
		t.Fatalf("replies len = %d, want 2", len(replies))
	}
	if _, err := s.ListReplies("nope"); err == nil {
		t.Fatal("expect error for missing parent")
	}
}

func TestContentTransition(t *testing.T) {
	s := newTestService()
	// 创建一个 draft 内容
	c, err := s.CreateContent(model.Content{Title: "文章Z", Body: "正文", AuthorID: "u1", Status: model.ContentDraft})
	if err != nil {
		t.Fatalf("create content: %v", err)
	}

	pub, err := s.PublishContent(c.ID)
	if err != nil || pub.Status != model.ContentPublished {
		t.Fatalf("publish: %v", err)
	}
	arch, err := s.ArchiveContent(c.ID)
	if err != nil || arch.Status != model.ContentArchived {
		t.Fatalf("archive: %v", err)
	}
	// 归档后可重新发布
	pub2, err := s.PublishContent(c.ID)
	if err != nil || pub2.Status != model.ContentPublished {
		t.Fatalf("republish: %v", err)
	}
	// 已发布不能再发布（无 published->published 的重复流转）
	if _, err := s.PublishContent(c.ID); err == nil {
		t.Fatal("expect error for publishing twice")
	}
}

func TestListPagination(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章P")
	for i := 0; i < 5; i++ {
		if _, err := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "评论"}); err != nil {
			t.Fatalf("comment: %v", err)
		}
	}
	items, total, err := s.ListComments(model.CommentFilter{}, 1, 2)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 5 || len(items) != 2 {
		t.Fatalf("page1: total=%d len=%d", total, len(items))
	}
	items, _, _ = s.ListComments(model.CommentFilter{}, 3, 2)
	if len(items) != 1 {
		t.Fatalf("page3 len = %d, want 1", len(items))
	}
	// 超界页
	items, total, _ = s.ListComments(model.CommentFilter{}, 99, 2)
	if len(items) != 0 || total != 5 {
		t.Fatalf("page99: len=%d total=%d", len(items), total)
	}
}

func TestListCommentFilter(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章F1")
	if _, err := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "正常评论"}); err != nil {
		t.Fatalf("comment: %v", err)
	}
	if _, err := s.CreateRule(model.Rule{Name: "广告", Type: model.RuleTypeKeyword, Pattern: "广告", Action: model.RuleActionBlock, Enabled: true}); err != nil {
		t.Fatalf("rule: %v", err)
	}
	if _, err := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u3", Body: "广告内容"}); err != nil {
		t.Fatalf("comment: %v", err)
	}

	items, total, _ := s.ListComments(model.CommentFilter{AuthorID: "u3"}, 1, 20)
	if total != 1 || items[0].AuthorID != "u3" {
		t.Fatalf("filter by author: total=%d", total)
	}
	items, total, _ = s.ListComments(model.CommentFilter{Status: model.CommentRejected}, 1, 20)
	if total != 1 || items[0].Status != model.CommentRejected {
		t.Fatalf("filter by status: total=%d", total)
	}
	items, total, _ = s.ListComments(model.CommentFilter{Keyword: "广告"}, 1, 20)
	if total != 1 {
		t.Fatalf("filter by keyword: total=%d", total)
	}
}

func TestBatchReviewPartialFailure(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章B1")
	if _, err := s.CreateRule(model.Rule{Name: "待审", Type: model.RuleTypeKeyword, Pattern: "批量", Action: model.RuleActionFlag, Enabled: true}); err != nil {
		t.Fatalf("rule: %v", err)
	}
	var pendingID string
	for i := 0; i < 2; i++ {
		cm, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "批量评论"})
		pendingID = cm.ID
	}
	// 混入一个不存在的 ID
	success, failed, err := s.BatchReview([]string{pendingID, "nope"}, "admin", model.ReviewApprove, "")
	if err != nil {
		t.Fatalf("batch: %v", err)
	}
	if success != 1 || failed != 1 {
		t.Fatalf("success=%d failed=%d, want 1/1", success, failed)
	}
}
