package service

import (
	"testing"

	"commentmod/internal/model"
)

func TestRulePriorityBlockWins(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章PR")

	// 低优先级 flag 规则，高优先级 block 规则
	if _, err := s.CreateRule(model.Rule{Name: "敏感词", Type: model.RuleTypeKeyword, Pattern: "敏感", Action: model.RuleActionFlag, Priority: 1, Enabled: true}); err != nil {
		t.Fatalf("flag rule: %v", err)
	}
	if _, err := s.CreateRule(model.Rule{Name: "广告词", Type: model.RuleTypeKeyword, Pattern: "广告", Action: model.RuleActionBlock, Priority: 10, Enabled: true}); err != nil {
		t.Fatalf("block rule: %v", err)
	}
	// 同时命中两个规则，block 优先级更高 -> rejected
	cm, err := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "广告敏感内容"})
	if err != nil {
		t.Fatalf("comment: %v", err)
	}
	if cm.Status != model.CommentRejected {
		t.Fatalf("status = %s, want rejected (block priority)", cm.Status)
	}
}

func TestDisabledRuleIgnored(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章DI")
	if _, err := s.CreateRule(model.Rule{Name: "禁用词", Type: model.RuleTypeKeyword, Pattern: "广告", Action: model.RuleActionBlock, Enabled: false}); err != nil {
		t.Fatalf("rule: %v", err)
	}
	cm, err := s.CreateComment(model.Comment{ContentID: c.ID, AuthorID: "u2", Body: "广告内容"})
	if err != nil {
		t.Fatalf("comment: %v", err)
	}
	if cm.Status != model.CommentApproved {
		t.Fatalf("status = %s, want approved (rule disabled)", cm.Status)
	}
}

func TestListRulesSortedByPriority(t *testing.T) {
	s := newTestService()
	if _, err := s.CreateRule(model.Rule{Name: "低", Type: model.RuleTypeKeyword, Pattern: "a", Action: model.RuleActionFlag, Priority: 1, Enabled: true}); err != nil {
		t.Fatalf("rule: %v", err)
	}
	if _, err := s.CreateRule(model.Rule{Name: "高", Type: model.RuleTypeKeyword, Pattern: "b", Action: model.RuleActionBlock, Priority: 100, Enabled: true}); err != nil {
		t.Fatalf("rule: %v", err)
	}
	rules, err := s.ListRules()
	if err != nil {
		t.Fatalf("list rules: %v", err)
	}
	if rules[0].Name != "高" {
		t.Fatalf("first rule = %s, want 高", rules[0].Name)
	}
}

func TestUpdateRuleValidation(t *testing.T) {
	s := newTestService()
	r, _ := s.CreateRule(model.Rule{Name: "原", Type: model.RuleTypeKeyword, Pattern: "a", Action: model.RuleActionFlag, Enabled: true})
	// 更新为非法正则
	if _, err := s.UpdateRule(r.ID, model.Rule{Name: "原", Type: model.RuleTypeRegex, Pattern: "[", Action: model.RuleActionBlock}); err == nil {
		t.Fatal("expect error for invalid regex update")
	}
	// 正常更新
	updated, err := s.UpdateRule(r.ID, model.Rule{Name: "原", Type: model.RuleTypeRegex, Pattern: `\d+`, Action: model.RuleActionBlock, Priority: 5, Enabled: false})
	if err != nil || updated.Enabled != false || updated.Type != model.RuleTypeRegex {
		t.Fatalf("update: %v", err)
	}
	// 更新不存在的规则
	if _, err := s.UpdateRule("nope", model.Rule{Name: "x", Type: model.RuleTypeKeyword, Pattern: "a", Action: model.RuleActionBlock}); err == nil {
		t.Fatal("expect error for missing rule")
	}
}

func TestUpdateContentStatusGuard(t *testing.T) {
	s := newTestService()
	c, _ := s.CreateContent(model.Content{Title: "文章UG", Body: "正文", AuthorID: "u1", Status: model.ContentDraft})
	// 更新为非法状态
	if _, err := s.UpdateContent(c.ID, model.Content{Title: "新标题", Status: "bad"}); err == nil {
		t.Fatal("expect error for bad status")
	}
	// 正常更新标题与状态
	updated, err := s.UpdateContent(c.ID, model.Content{Title: "新标题", Status: model.ContentPublished})
	if err != nil || updated.Title != "新标题" || updated.Status != model.ContentPublished {
		t.Fatalf("update content: %v", err)
	}
	// 更新不存在的内容
	if _, err := s.UpdateContent("nope", model.Content{Title: "x"}); err == nil {
		t.Fatal("expect error for missing content")
	}
}

func TestCreateCommentMissingParentAndContent(t *testing.T) {
	s := newTestService()
	c := mustCreateContent(t, s, "文章MP")
	// 父评论不存在
	if _, err := s.CreateComment(model.Comment{ContentID: c.ID, ParentID: "nope", AuthorID: "u2", Body: "x"}); err == nil {
		t.Fatal("expect error for missing parent")
	}
	// 内容不存在
	if _, err := s.CreateComment(model.Comment{ContentID: "nope", AuthorID: "u2", Body: "x"}); err == nil {
		t.Fatal("expect error for missing content")
	}
}

func TestDeleteContentAndRule(t *testing.T) {
	s := newTestService()
	c, _ := s.CreateContent(model.Content{Title: "文章DC", Body: "正文", AuthorID: "u1"})
	if err := s.DeleteContent(c.ID); err != nil {
		t.Fatalf("delete content: %v", err)
	}
	if err := s.DeleteContent(c.ID); err == nil {
		t.Fatal("expect error for deleting twice")
	}
	r, _ := s.CreateRule(model.Rule{Name: "规则", Type: model.RuleTypeKeyword, Pattern: "a", Action: model.RuleActionFlag, Enabled: true})
	if err := s.DeleteRule(r.ID); err != nil {
		t.Fatalf("delete rule: %v", err)
	}
	if err := s.DeleteRule(r.ID); err == nil {
		t.Fatal("expect error for deleting rule twice")
	}
}
