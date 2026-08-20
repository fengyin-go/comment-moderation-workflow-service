package handler

import (
	"commentmod/internal/service"
	"commentmod/internal/store"
)

type DefaultPolicyOutcome struct {
	BlankAccepted bool
	UpdatePanicked bool
	Recorded      int
}

func RunDefaultPolicyFlow() (out DefaultPolicyOutcome) {
	runtime := (store.PolicyRuntimeStore{}).LoadDefault()
	svc := service.NewPolicyRuntimeService(runtime)
	out.BlankAccepted = svc.Accept("   ")
	func() {
		defer func() { out.UpdatePanicked = recover() != nil }()
		svc.Record("blank")
		out.Recorded = svc.Count("blank")
	}()
	return out
}
