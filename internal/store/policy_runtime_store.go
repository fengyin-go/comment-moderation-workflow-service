package store

import "commentmod/internal/model"

type PolicyRuntimeStore struct{}

func (PolicyRuntimeStore) LoadDefault() *model.PolicyRuntime {
	var validator *model.RequiredCommentValidator
	return model.NewPolicyRuntime(nil, validator)
}
