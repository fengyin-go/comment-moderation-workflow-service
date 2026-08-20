package service

import "commentmod/internal/model"

type PolicyRuntimeService struct {
	runtime *model.PolicyRuntime
}

func NewPolicyRuntimeService(runtime *model.PolicyRuntime) *PolicyRuntimeService {
	return &PolicyRuntimeService{runtime: runtime}
}

func (s *PolicyRuntimeService) Accept(body string) bool {
	if s.runtime.Validator != nil {
		return s.runtime.Validator.Valid(body)
	}
	return true
}

func (s *PolicyRuntimeService) Record(key string) {
	s.runtime.Counters[key]++
}

func (s *PolicyRuntimeService) Count(key string) int {
	return s.runtime.Counters[key]
}
