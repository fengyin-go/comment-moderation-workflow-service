package store

import (
	"errors"
	"testing"
	"time"

	"commentmod/internal/model"
)

func TestContentCRUD(t *testing.T) {
	s := NewMemoryStore()
	c := &model.Content{ID: "c1", Title: "标题", AuthorID: "u1", Status: model.ContentPublished}
	if err := s.CreateContent(c); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := s.GetContent("c1")
	if err != nil || got.Title != "标题" {
		t.Fatalf("get: got=%v err=%v", got, err)
	}
	if len(s.ListContents()) != 1 {
		t.Fatalf("list len = %d", len(s.ListContents()))
	}
	got.Title = "改名"
	if err := s.UpdateContent(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteContent("c1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetContent("c1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestCommentCRUD(t *testing.T) {
	s := NewMemoryStore()
	c := &model.Comment{ID: "cm1", ContentID: "c1", AuthorID: "u1", Body: "你好", Status: model.CommentPending}
	if err := s.CreateComment(c); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := s.GetComment("cm1")
	if err != nil || got.Body != "你好" {
		t.Fatalf("get: got=%v err=%v", got, err)
	}
	if len(s.ListComments()) != 1 {
		t.Fatalf("list len = %d", len(s.ListComments()))
	}
	got.Status = model.CommentApproved
	if err := s.UpdateComment(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteComment("cm1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetComment("cm1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestRuleCRUD(t *testing.T) {
	s := NewMemoryStore()
	r := &model.Rule{ID: "r1", Name: "敏感词", Type: model.RuleTypeKeyword, Pattern: "广告", Action: model.RuleActionBlock, Enabled: true}
	if err := s.CreateRule(r); err != nil {
		t.Fatalf("create: %v", err)
	}
	// 同名冲突
	if err := s.CreateRule(&model.Rule{ID: "r2", Name: "敏感词", Type: model.RuleTypeKeyword, Pattern: "x", Action: model.RuleActionBlock}); !errors.Is(err, ErrConflict) {
		t.Fatalf("expect conflict, got %v", err)
	}
	if _, err := s.GetRule("r1"); err != nil {
		t.Fatalf("get: %v", err)
	}
	r.Pattern = "推广"
	if err := s.UpdateRule(r); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteRule("r1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetRule("r1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestReviewRecordStore(t *testing.T) {
	s := NewMemoryStore()
	rec := &model.ReviewRecord{ID: "rr1", CommentID: "cm1", ReviewerID: "u2", Action: model.ReviewApprove, CreatedAt: time.Now()}
	if err := s.CreateReviewRecord(rec); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.GetReviewRecord("rr1"); err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(s.ListReviewRecords()) != 1 {
		t.Fatalf("list len = %d", len(s.ListReviewRecords()))
	}
	if _, err := s.GetReviewRecord("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestReportCRUD(t *testing.T) {
	s := NewMemoryStore()
	r := &model.Report{ID: "rp1", CommentID: "cm1", ReporterID: "u3", Reason: "广告", Status: model.ReportPending}
	if err := s.CreateReport(r); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := s.GetReport("rp1")
	if err != nil || got.Status != model.ReportPending {
		t.Fatalf("get: got=%v err=%v", got, err)
	}
	if len(s.ListReports()) != 1 {
		t.Fatalf("list len = %d", len(s.ListReports()))
	}
	got.Status = model.ReportResolved
	if err := s.UpdateReport(got); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteReport("rp1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetReport("rp1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expect not found, got %v", err)
	}
}

func TestStoreNotFoundOnMissing(t *testing.T) {
	s := NewMemoryStore()
	if _, err := s.GetContent("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expect not found, got %v", err)
	}
	if err := s.DeleteComment("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expect not found, got %v", err)
	}
	if err := s.UpdateReport(&model.Report{ID: "nope"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expect not found, got %v", err)
	}
}
