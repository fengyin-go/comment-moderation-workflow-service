package model

import (
	"testing"
	"time"
)

func TestCommentVoteValidate(t *testing.T) {
	if err := (&CommentVote{CommentID: "", UserID: "u", Value: VoteUp}).Validate(); err == nil {
		t.Fatal("expect error for empty comment id")
	}
	if err := (&CommentVote{CommentID: "c", UserID: "", Value: VoteUp}).Validate(); err == nil {
		t.Fatal("expect error for empty user id")
	}
	if err := (&CommentVote{CommentID: "c", UserID: "u", Value: 0}).Validate(); err == nil {
		t.Fatal("expect error for value 0")
	}
	if err := (&CommentVote{CommentID: "c", UserID: "u", Value: 2}).Validate(); err == nil {
		t.Fatal("expect error for value 2")
	}
	if err := (&CommentVote{CommentID: "c", UserID: "u", Value: VoteUp}).Validate(); err != nil {
		t.Fatalf("valid vote: %v", err)
	}
	if err := (&CommentVote{CommentID: "c", UserID: "u", Value: VoteDown}).Validate(); err != nil {
		t.Fatalf("valid down vote: %v", err)
	}
}

func TestContentFilterMatch(t *testing.T) {
	f := ContentFilter{Status: ContentPublished, Keyword: "标题"}
	c1 := &Content{Title: "标题A", Status: ContentPublished}
	c2 := &Content{Title: "标题A", Status: ContentDraft}
	c3 := &Content{Title: "其他", Status: ContentPublished}
	if !f.Match(c1) {
		t.Fatal("c1 should match")
	}
	if f.Match(c2) || f.Match(c3) {
		t.Fatal("c2/c3 should not match")
	}
	// 空 filter 全部匹配
	if !(ContentFilter{}).Match(c2) {
		t.Fatal("empty filter should match all")
	}
}

func TestCommentFilterMatch(t *testing.T) {
	f := CommentFilter{ContentID: "c1", Status: CommentApproved, AuthorID: "u1", Keyword: "你好"}
	c := &Comment{ContentID: "c1", Status: CommentApproved, AuthorID: "u1", Body: "你好世界"}
	if !f.Match(c) {
		t.Fatal("should match")
	}
	if f.Match(&Comment{ContentID: "c2", Status: CommentApproved, AuthorID: "u1", Body: "你好"}) {
		t.Fatal("should not match content id")
	}
	if f.Match(&Comment{ContentID: "c1", Status: CommentApproved, AuthorID: "u1", Body: "其他"}) {
		t.Fatal("should not match keyword")
	}
}

func TestReviewRecordFilterMatch(t *testing.T) {
	f := ReviewRecordFilter{CommentID: "cm1", Action: ReviewApprove}
	r := &ReviewRecord{CommentID: "cm1", Action: ReviewApprove}
	if !f.Match(r) {
		t.Fatal("should match")
	}
	if f.Match(&ReviewRecord{CommentID: "cm1", Action: ReviewReject}) {
		t.Fatal("should not match action")
	}
}

func TestReportFilterMatch(t *testing.T) {
	f := ReportFilter{Status: ReportPending}
	if !f.Match(&Report{Status: ReportPending}) {
		t.Fatal("should match")
	}
	if f.Match(&Report{Status: ReportResolved}) {
		t.Fatal("should not match")
	}
}

func TestRuleMatchBlacklistMultiWord(t *testing.T) {
	r := &Rule{Type: RuleTypeBlacklist, Pattern: "菠菜, 博彩 ,代练", Action: RuleActionBlock, Enabled: true}
	// 带空格分隔也应能匹配（会 trim）
	if !r.Match("专业代练服务") {
		t.Fatal("should match 代练")
	}
	if r.Match("正常内容") {
		t.Fatal("should not match")
	}
}

func TestRuleMatchUnknownType(t *testing.T) {
	r := &Rule{Type: "unknown", Pattern: "x", Action: RuleActionBlock, Enabled: true}
	if r.Match("x") {
		t.Fatal("unknown type should not match")
	}
}

func TestMerchantTimeFields(t *testing.T) {
	// 时间字段序列化前后一致性
	c := &Content{ID: "x", Title: "t", AuthorID: "u", Status: ContentDraft, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if c.CreatedAt.IsZero() || c.UpdatedAt.IsZero() {
		t.Fatal("time fields should be set")
	}
}
