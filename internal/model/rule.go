package model

import (
	"regexp"
	"strings"
	"time"
)

const (
	RuleTypeKeyword   = "keyword"
	RuleTypeRegex     = "regex"
	RuleTypeBlacklist = "blacklist"
)

const (
	RuleActionBlock = "block" // 命中直接拒绝
	RuleActionFlag  = "flag"  // 命中标记待人工审核
)

// Rule 审核规则，用于自动审核评论。
type Rule struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Pattern   string    `json:"pattern"`
	Action    string    `json:"action"`
	Priority  int       `json:"priority"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (r *Rule) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Pattern = strings.TrimSpace(r.Pattern)
	if r.Name == "" {
		return NewValidationError("name", "规则名称不能为空")
	}
	if r.Pattern == "" {
		return NewValidationError("pattern", "匹配模式不能为空")
	}
	if r.Type != RuleTypeKeyword && r.Type != RuleTypeRegex && r.Type != RuleTypeBlacklist {
		return NewValidationError("type", "规则类型不合法")
	}
	if r.Type == RuleTypeRegex {
		if _, err := regexp.Compile(r.Pattern); err != nil {
			return NewValidationError("pattern", "正则表达式不合法: "+err.Error())
		}
	}
	if r.Action != RuleActionBlock && r.Action != RuleActionFlag {
		return NewValidationError("action", "规则动作不合法")
	}
	return nil
}

// Match 判断文本是否命中该规则。
func (r *Rule) Match(text string) bool {
	if !r.Enabled {
		return false
	}
	switch r.Type {
	case RuleTypeKeyword:
		return strings.Contains(text, r.Pattern)
	case RuleTypeRegex:
		re, err := regexp.Compile(r.Pattern)
		if err != nil {
			return false
		}
		return re.MatchString(text)
	case RuleTypeBlacklist:
		// 黑名单：文本中的词条与模式精确匹配（按逗号分隔多词条）
		for _, word := range strings.Split(r.Pattern, ",") {
			if strings.TrimSpace(word) != "" && strings.Contains(text, strings.TrimSpace(word)) {
				return true
			}
		}
		return false
	default:
		return false
	}
}
