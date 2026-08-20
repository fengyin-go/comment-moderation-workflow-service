package service

import (
	"testing"

	"commentmod/internal/model"
)

// TestFullModerationLifecycle 服务层完整生命周期：内容 -> 规则 -> 评论自动审核 -> 人工审核 -> 举报。
func TestFullModerationLifecycle(t *testing.T) {
	s := newTestService()
	c, _ := s.CreateContent(model.Content{Title: "文章", Body: "正文", AuthorID: "u1", Status: model.ContentPublished})

	// 规则
	if _, err := s.CreateRule(model.Rule{Name: "广告", Type: model.RuleTypeKeyword, Pattern: "广告", Action: model.RuleActionBlock, Enabled: true}); err != nil {
		t.Fatalf("rule: %v", err)
	}
	// 自动审核：block
	rejected, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "广告"})
	if rejected.Status != model.CommentRejected {
		t.Fatalf("status = %s", rejected.Status)
	}
	// 自动审核：通过
	approved, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u3", Body: "正常"})
	if approved.Status != model.CommentApproved {
		t.Fatalf("status = %s", approved.Status)
	}
	// 举报通过评论
	rep, _ := s.CreateReport(model.Report{CommentID: approved.ID, ReporterID: "u4", Reason: "疑似"})
	// 驳回举报
	dismissed, err := s.DismissReport(rep.ID)
	if err != nil || dismissed.Status != model.ReportDismissed {
		t.Fatalf("dismiss: %v", err)
	}
	// 统计校验
	stats, _ := s.GetStats()
	if stats.Comments.Total != 2 || stats.Comments.Approved != 1 || stats.Comments.Rejected != 1 {
		t.Fatalf("stats = %+v", stats.Comments)
	}
	if stats.Reports.Dismissed != 1 {
		t.Fatalf("dismissed reports = %d", stats.Reports.Dismissed)
	}
}

func TestCreateReportOnMissingComment(t *testing.T) {
	s := newTestService()
	if _, err := s.CreateReport(model.Report{CommentID: "nope", ReporterID: "u", Reason: "x"}); err == nil {
		t.Fatal("expect error for missing comment")
	}
	if _, err := s.CreateReport(model.Report{CommentID: "c", ReporterID: "", Reason: "x"}); err == nil {
		t.Fatal("expect error for empty reporter")
	}
}

func TestListReportsFilteredAndPaged(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章LR")
	cm, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "正常"})

	for i := 0; i < 3; i++ {
		if _, err := s.CreateReport(model.Report{CommentID: cm.ID, ReporterID: "u" + string(rune('a'+i)), Reason: "广告"}); err != nil {
			t.Fatalf("report: %v", err)
		}
	}
	items, total, _ := s.ListReports(model.ReportFilter{Status: model.ReportPending}, 1, 2)
	if total != 3 || len(items) != 2 {
		t.Fatalf("total=%d len=%d", total, len(items))
	}
	// 无匹配
	items, total, _ = s.ListReports(model.ReportFilter{Status: model.ReportResolved}, 1, 20)
	if total != 0 || len(items) != 0 {
		t.Fatalf("resolved total=%d", total)
	}
}

func TestListReviewRecordsFiltered(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章RR")
	if _, err := s.CreateRule(model.Rule{Name: "待审", Type: model.RuleTypeKeyword, Pattern: "检查", Action: model.RuleActionFlag, Enabled: true}); err != nil {
		t.Fatalf("rule: %v", err)
	}
	cm, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "需要检查"})
	if _, err := s.ReviewComment(cm.ID, "admin", model.ReviewApprove, "ok"); err != nil {
		t.Fatalf("review: %v", err)
	}
	items, total, _ := s.ListReviewRecords(model.ReviewRecordFilter{Action: model.ReviewApprove}, 1, 20)
	if total != 1 || items[0].ReviewerID != "admin" {
		t.Fatalf("records = %d", total)
	}
	items, total, _ = s.ListReviewRecords(model.ReviewRecordFilter{Action: model.ReviewReject}, 1, 20)
	if total != 0 {
		t.Fatalf("reject records = %d", total)
	}
}

func TestVoteListAndUnvoteMissing(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章VL")
	cm, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "正常"})
	if _, err := s.Vote(cm.ID, "u1", model.VoteUp); err != nil {
		t.Fatalf("vote: %v", err)
	}
	if _, err := s.Vote(cm.ID, "u2", model.VoteUp); err != nil {
		t.Fatalf("vote: %v", err)
	}
	votes, err := s.ListCommentVotes(cm.ID)
	if err != nil || len(votes) != 2 {
		t.Fatalf("votes len = %d, err=%v", len(votes), err)
	}
	// 取消不存在的投票
	if err := s.Unvote(cm.ID, "nope"); err == nil {
		t.Fatal("expect error for unvote missing")
	}
	// 列不存在评论的投票
	if _, err := s.ListCommentVotes("nope"); err == nil {
		t.Fatal("expect error for missing comment")
	}
}
