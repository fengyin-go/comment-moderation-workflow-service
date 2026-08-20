package service

import (
	"commentmod/internal/model"
	"commentmod/internal/store"
)

type ScriptedGateway struct {
	Errors []error
	Calls  int
}

func (g *ScriptedGateway) Call() error {
	err := g.Errors[g.Calls]
	g.Calls++
	return err
}

type GatewayOutcome struct{ Status, Calls, Writes int }

func RunGatewayModeration(g *ScriptedGateway, attempts *store.GatewayAttemptStore) GatewayOutcome {
	for i := 0; i < len(g.Errors); i++ {
		attempts.Stage()
		err := model.NormalizeGatewayError(g.Call())
		if err != nil {
			// 失败的尝试不应落库：业务拒绝直接返回，临时故障回滚后重试。
			attempts.Rollback()
			if model.IsBusinessGatewayError(err) {
				return GatewayOutcome{Status: 422, Calls: g.Calls, Writes: attempts.Writes()}
			}
			continue
		}
		attempts.Commit("moderation-request")
		return GatewayOutcome{Status: 200, Calls: g.Calls, Writes: attempts.Writes()}
	}
	return GatewayOutcome{Status: 503, Calls: g.Calls, Writes: attempts.Writes()}
}
