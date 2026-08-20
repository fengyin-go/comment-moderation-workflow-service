package model

import "strings"

type CommentValidator interface {
	Valid(string) bool
}

type RequiredCommentValidator struct{}

func (v *RequiredCommentValidator) Valid(body string) bool {
	if v == nil {
		return true
	}
	return strings.TrimSpace(body) != ""
}

type PolicyRuntime struct {
	Counters  map[string]int
	Validator CommentValidator
}

func NewPolicyRuntime(counters map[string]int, validator CommentValidator) *PolicyRuntime {
	return &PolicyRuntime{Counters: counters, Validator: validator}
}
