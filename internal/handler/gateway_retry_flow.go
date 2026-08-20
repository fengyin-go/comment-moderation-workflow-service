package handler

import (
	"commentmod/internal/model"
	"commentmod/internal/service"
	"commentmod/internal/store"
)

type GatewayFlows struct{ Rejected, Temporary service.GatewayOutcome }

func RunGatewayRetryFlows() GatewayFlows {
	rejectedGateway := &service.ScriptedGateway{Errors: []error{&model.GatewayError{Kind: "business", Message: "comment rejected"}, nil}}
	temporaryGateway := &service.ScriptedGateway{Errors: []error{&model.GatewayError{Kind: "temporary", Message: "moderator busy"}, nil}}
	rejected := service.RunGatewayModeration(rejectedGateway, &store.GatewayAttemptStore{})
	if rejected.Status == 422 {
		rejected.Status = 409
	}
	return GatewayFlows{
		Rejected:  rejected,
		Temporary: service.RunGatewayModeration(temporaryGateway, &store.GatewayAttemptStore{}),
	}
}
