package model

import "testing"

func TestRuleMatchKeyword(t *testing.T) {
	r := &Rule{Type: RuleTypeKeyword, Pattern: "广告", Action: RuleActionBlock, Enabled: true}
	cases := []struct {
		text string
		want bool
	}{
		{"这里有广告推广", true},
		{"广告", true},
		{"正常内容", false},
		{"", false},
	}
	for _, c := range cases {
		if got := r.Match(c.text); got != c.want {
			t.Fatalf("Match(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}

func TestRuleMatchRegex(t *testing.T) {
	r := &Rule{Type: RuleTypeRegex, Pattern: `1[3-9]\d{9}`, Action: RuleActionBlock, Enabled: true}
	cases := []struct {
		text string
		want bool
	}{
		{"联系我 13812345678", true},
		{"电话 19999999999", true},
		{"电话 12345678901", false},
		{"无号码", false},
	}
	for _, c := range cases {
		if got := r.Match(c.text); got != c.want {
			t.Fatalf("Match(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}

func TestRuleMatchBlacklist(t *testing.T) {
	r := &Rule{Type: RuleTypeBlacklist, Pattern: "菠菜,博彩,代练", Action: RuleActionBlock, Enabled: true}
	cases := []struct {
		text string
		want bool
	}{
		{"专业代练", true},
		{"博彩平台", true},
		{"正常评论", false},
	}
	for _, c := range cases {
		if got := r.Match(c.text); got != c.want {
			t.Fatalf("Match(%q) = %v, want %v", c.text, got, c.want)
		}
	}
}

func TestRuleMatchDisabled(t *testing.T) {
	r := &Rule{Type: RuleTypeKeyword, Pattern: "广告", Action: RuleActionBlock, Enabled: false}
	if r.Match("广告") {
		t.Fatal("disabled rule should not match")
	}
}

func TestRuleValidate(t *testing.T) {
	// 非法类型
	if err := (&Rule{Name: "r", Type: "bad", Pattern: "x", Action: RuleActionBlock}).Validate(); err == nil {
		t.Fatal("expect error for bad type")
	}
	// 非法动作
	if err := (&Rule{Name: "r", Type: RuleTypeKeyword, Pattern: "x", Action: "bad"}).Validate(); err == nil {
		t.Fatal("expect error for bad action")
	}
	// 非法正则
	if err := (&Rule{Name: "r", Type: RuleTypeRegex, Pattern: "[", Action: RuleActionBlock}).Validate(); err == nil {
		t.Fatal("expect error for invalid regex")
	}
	// 空名称
	if err := (&Rule{Name: "", Type: RuleTypeKeyword, Pattern: "x", Action: RuleActionBlock}).Validate(); err == nil {
		t.Fatal("expect error for empty name")
	}
	// 合法
	if err := (&Rule{Name: "r", Type: RuleTypeRegex, Pattern: `\d+`, Action: RuleActionFlag}).Validate(); err != nil {
		t.Fatalf("valid rule should pass: %v", err)
	}
}

func TestCommentTransition(t *testing.T) {
	cases := []struct {
		from, to string
		want     bool
	}{
		{CommentPending, CommentApproved, true},
		{CommentPending, CommentRejected, true},
		{CommentApproved, CommentPending, false},
		{CommentRejected, CommentApproved, false},
		{CommentApproved, CommentApproved, false},
	}
	for _, c := range cases {
		if got := CanTransitionComment(c.from, c.to); got != c.want {
			t.Fatalf("CanTransitionComment(%s,%s)=%v want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestReportTransition(t *testing.T) {
	cases := []struct {
		from, to string
		want     bool
	}{
		{ReportPending, ReportResolved, true},
		{ReportPending, ReportDismissed, true},
		{ReportResolved, ReportPending, false},
		{ReportDismissed, ReportResolved, false},
	}
	for _, c := range cases {
		if got := CanTransitionReport(c.from, c.to); got != c.want {
			t.Fatalf("CanTransitionReport(%s,%s)=%v want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestContentValidate(t *testing.T) {
	if err := (&Content{Title: "   ", AuthorID: "u"}).Validate(); err == nil {
		t.Fatal("expect error for empty title")
	}
	if err := (&Content{Title: "t", AuthorID: ""}).Validate(); err == nil {
		t.Fatal("expect error for empty author")
	}
	c := &Content{Title: "  标题  ", AuthorID: "u"}
	if err := c.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if c.Title != "标题" {
		t.Fatalf("title not trimmed: %q", c.Title)
	}
	if c.Status != ContentDraft {
		t.Fatalf("default status = %s, want draft", c.Status)
	}
}

func TestCommentValidate(t *testing.T) {
	if err := (&Comment{ContentID: "c", AuthorID: "u", Body: "  "}).Validate(); err == nil {
		t.Fatal("expect error for empty body")
	}
	if err := (&Comment{ContentID: "", AuthorID: "u", Body: "x"}).Validate(); err == nil {
		t.Fatal("expect error for empty content id")
	}
	cm := &Comment{ContentID: "c", AuthorID: "u", Body: "  你好  "}
	if err := cm.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if cm.Body != "你好" {
		t.Fatalf("body not trimmed: %q", cm.Body)
	}
}

func TestReportValidate(t *testing.T) {
	if err := (&Report{CommentID: "", ReporterID: "u", Reason: "r"}).Validate(); err == nil {
		t.Fatal("expect error for empty comment id")
	}
	if err := (&Report{CommentID: "c", ReporterID: "", Reason: "r"}).Validate(); err == nil {
		t.Fatal("expect error for empty reporter")
	}
	r := &Report{CommentID: "c", ReporterID: "u", Reason: "广告"}
	if err := r.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if r.Status != ReportPending {
		t.Fatalf("default status = %s, want pending", r.Status)
	}
}
