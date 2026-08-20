package service

import (
	"testing"

	"commentmod/internal/config"
	"commentmod/internal/model"
	"commentmod/internal/store"
	"commentmod/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func mustCreateContent(t *testing.T, s *Service, title string) *model.Content {
	t.Helper()
	c, err := s.CreateContent(model.Content{Title: title, Body: "正文", AuthorID: "u1", Status: model.ContentPublished})
	if err != nil {
		t.Fatalf("create content: %v", err)
	}
	return c
}

func TestAutoReviewWithoutRules(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章A")

	cm, err := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "正常评论"})
	if err != nil {
		t.Fatalf("create comment: %v", err)
	}
	if cm.Status != model.CommentApproved {
		t.Fatalf("status = %s, want approved", cm.Status)
	}
}

func TestAutoReviewBlockRule(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章B")
	if _, err := s.CreateRule(model.Rule{Name: "广告词", Type: model.RuleTypeKeyword, Pattern: "广告", Action: model.RuleActionBlock, Enabled: true}); err != nil {
		t.Fatalf("create rule: %v", err)
	}
	cm, err := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "这里有广告推广"})
	if err != nil {
		t.Fatalf("create comment: %v", err)
	}
	if cm.Status != model.CommentRejected {
		t.Fatalf("status = %s, want rejected", cm.Status)
	}
	if cm.ReviewReason == "" {
		t.Fatal("review reason should not be empty")
	}
}

func TestAutoReviewFlagRule(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章C")
	if _, err := s.CreateRule(model.Rule{Name: "待审词", Type: model.RuleTypeKeyword, Pattern: "敏感", Action: model.RuleActionFlag, Enabled: true}); err != nil {
		t.Fatalf("create rule: %v", err)
	}
	cm, err := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "包含敏感内容"})
	if err != nil {
		t.Fatalf("create comment: %v", err)
	}
	if cm.Status != model.CommentPending {
		t.Fatalf("status = %s, want pending", cm.Status)
	}
}

func TestRegexRuleMatch(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章D")
	if _, err := s.CreateRule(model.Rule{Name: "手机号", Type: model.RuleTypeRegex, Pattern: `1[3-9]\d{9}`, Action: model.RuleActionBlock, Enabled: true}); err != nil {
		t.Fatalf("create rule: %v", err)
	}
	cm, err := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "联系我 13812345678"})
	if err != nil {
		t.Fatalf("create comment: %v", err)
	}
	if cm.Status != model.CommentRejected {
		t.Fatalf("status = %s, want rejected", cm.Status)
	}
}

func TestReviewCommentApprove(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章E")
	if _, err := s.CreateRule(model.Rule{Name: "待审", Type: model.RuleTypeKeyword, Pattern: "检查", Action: model.RuleActionFlag, Enabled: true}); err != nil {
		t.Fatalf("create rule: %v", err)
	}
	cm, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "需要检查"})

	reviewed, err := s.ReviewComment(cm.ID, "admin", model.ReviewApprove, "核实通过")
	if err != nil {
		t.Fatalf("review: %v", err)
	}
	if reviewed.Status != model.CommentApproved {
		t.Fatalf("status = %s, want approved", reviewed.Status)
	}
	// 审核记录已写入
	records, total, _ := s.ListReviewRecords(model.ReviewRecordFilter{}, 1, 20)
	if total != 1 || records[0].Action != model.ReviewApprove {
		t.Fatalf("review records total=%d", total)
	}
	// 内容评论计数联动
	content, _ := s.GetContent(c.ID)
	if content.CommentCount != 1 {
		t.Fatalf("comment count = %d, want 1", content.CommentCount)
	}
}

func TestReviewCommentRejectAndGuard(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章F")
	// flag 规则制造 pending 评论
	if _, err := s.CreateRule(model.Rule{Name: "待审", Type: model.RuleTypeKeyword, Pattern: "另一条", Action: model.RuleActionFlag, Enabled: true}); err != nil {
		t.Fatalf("create rule: %v", err)
	}
	cm, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "正常评论"}) // approved

	// 非 pending 不可审核
	if _, err := s.ReviewComment(cm.ID, "admin", model.ReviewReject, ""); err == nil {
		t.Fatal("expect error for reviewing non-pending comment")
	}
	// 非法动作
	pending, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "另一条"}) // pending
	if _, err := s.ReviewComment(pending.ID, "admin", "nope", ""); err == nil {
		t.Fatal("expect error for invalid action")
	}
	// 正常拒绝
	reviewed, err := s.ReviewComment(pending.ID, "admin", model.ReviewReject, "违规")
	if err != nil || reviewed.Status != model.CommentRejected {
		t.Fatalf("review reject: %v", err)
	}
}

func TestBatchReview(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章G")
	// flag 规则制造 pending 评论
	if _, err := s.CreateRule(model.Rule{Name: "待审", Type: model.RuleTypeKeyword, Pattern: "批量", Action: model.RuleActionFlag, Enabled: true}); err != nil {
		t.Fatalf("create rule: %v", err)
	}
	ids := []string{}
	for i := 0; i < 3; i++ {
		cm, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "批量评论"})
		ids = append(ids, cm.ID)
	}
	success, failed, err := s.BatchReview(ids, "admin", model.ReviewApprove, "批量通过")
	if err != nil {
		t.Fatalf("batch: %v", err)
	}
	if success != 3 || failed != 0 {
		t.Fatalf("success=%d failed=%d", success, failed)
	}
	content, _ := s.GetContent(c.ID)
	if content.CommentCount != 3 {
		t.Fatalf("comment count = %d, want 3", content.CommentCount)
	}
	// 空列表
	if _, _, err := s.BatchReview(nil, "admin", model.ReviewApprove, ""); err == nil {
		t.Fatal("expect error for empty ids")
	}
}

func TestReportLifecycle(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章H")
	cm, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "正常"})

	rep, err := s.CreateReport(model.Report{CommentID: cm.ID, ReporterID: "u3", Reason: "疑似广告"})
	if err != nil {
		t.Fatalf("create report: %v", err)
	}
	if rep.Status != model.ReportPending {
		t.Fatalf("status = %s, want pending", rep.Status)
	}
	// 举报不存在的评论
	if _, err := s.CreateReport(model.Report{CommentID: "nope", ReporterID: "u3", Reason: "x"}); err == nil {
		t.Fatal("expect error for missing comment")
	}
	// resolve
	resolved, err := s.ResolveReport(rep.ID)
	if err != nil || resolved.Status != model.ReportResolved {
		t.Fatalf("resolve: %v", err)
	}
	// 已 resolve 不能再流转
	if _, err := s.ResolveReport(rep.ID); err == nil {
		t.Fatal("expect error for resolving twice")
	}
}

func TestReportDismiss(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章I")
	cm, _ := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "正常"})
	rep, _ := s.CreateReport(model.Report{CommentID: cm.ID, ReporterID: "u3", Reason: "误报"})
	dismissed, err := s.DismissReport(rep.ID)
	if err != nil || dismissed.Status != model.ReportDismissed {
		t.Fatalf("dismiss: %v", err)
	}
}

func TestGetStats(t *testing.T) {
	s := newTestService()
	c1 := mustCreateContent(t, s, "文章J")
	c2 := mustCreateContent(t, s, "文章K")

	if _, err := s.CreateRule(model.Rule{Name: "r1", Type: model.RuleTypeKeyword, Pattern: "广告", Action: model.RuleActionBlock, Enabled: true}); err != nil {
		t.Fatalf("create rule: %v", err)
	}
	if _, err := s.CreateRule(model.Rule{Name: "r2", Type: model.RuleTypeKeyword, Pattern: "待审", Action: model.RuleActionFlag, Enabled: true}); err != nil {
		t.Fatalf("create rule: %v", err)
	}
	if _, err := s.CreateRule(model.Rule{Name: "r3", Type: model.RuleTypeKeyword, Pattern: "x", Action: model.RuleActionBlock, Enabled: false}); err != nil {
		t.Fatalf("create rule: %v", err)
	}

	// c1: 2 approved, 1 rejected；c2: 1 pending
	for i := 0; i < 2; i++ {
		if _, err := s.CreateComment(model.Comment{ContentID: c1.ID, AuthorID: "u", Body: "正常评论"}); err != nil {
			t.Fatalf("comment: %v", err)
		}
	}
	if _, err := s.CreateComment(model.Comment{ContentID: c1.ID, AuthorID: "u", Body: "广告内容"}); err != nil {
		t.Fatalf("comment: %v", err)
	}
	if _, err := s.CreateComment(model.Comment{ContentID: c2.ID, AuthorID: "u", Body: "待审评论"}); err != nil {
		t.Fatalf("comment: %v", err)
	}

	stats, err := s.GetStats()
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if stats.Contents != 2 {
		t.Fatalf("contents = %d, want 2", stats.Contents)
	}
	if stats.Comments.Total != 4 || stats.Comments.Approved != 2 || stats.Comments.Pending != 1 || stats.Comments.Rejected != 1 {
		t.Fatalf("comments = %+v", stats.Comments)
	}
	if stats.ApprovalRate != 2.0/3.0 {
		t.Fatalf("approval rate = %v, want %v", stats.ApprovalRate, 2.0/3.0)
	}
	if stats.EnabledRules != 2 {
		t.Fatalf("enabled rules = %d, want 2", stats.EnabledRules)
	}
	if len(stats.PerContent) != 2 {
		t.Fatalf("per content len = %d, want 2", len(stats.PerContent))
	}
}

func TestBlacklistRuleMatch(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章L")
	if _, err := s.CreateRule(model.Rule{Name: "黑名单", Type: model.RuleTypeBlacklist, Pattern: "菠菜,博彩,代练", Action: model.RuleActionBlock, Enabled: true}); err != nil {
		t.Fatalf("create rule: %v", err)
	}
	cm, err := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "专业代练服务"})
	if err != nil {
		t.Fatalf("create comment: %v", err)
	}
	if cm.Status != model.CommentRejected {
		t.Fatalf("status = %s, want rejected", cm.Status)
	}
}

func TestCommentParentGuard(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章M")
	if _, err := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "x", ParentID: "nope"}); err == nil {
		t.Fatal("expect error for missing parent comment")
	}
	// 评论不存在的内容
	if _, err := s.CreateComment(model.Comment{ContentID: "nope", AuthorID: "u2", Body: "x"}); err == nil {
		t.Fatal("expect error for missing content")
	}
}
