package handler

import (
	"commentmod/internal/model"
	"commentmod/internal/service"
	"commentmod/internal/store"
)

type PublishFlowOutcome struct {
	Commits       int
	Events, Audit []string
}

func RunPublishRetryFlow() PublishFlowOutcome {
	ledger := &store.ModerationLedger{}
	publisher := &service.ModerationPublisher{}
	audit := &service.ModerationAudit{}
	for attempt := 0; attempt < 2; attempt++ {
		tx := ledger.Begin()
		audit.Add("success")
		err := publisher.Publish("review-r1")
		if err != nil {
			audit.Add("failed")
			_ = (model.PublishAttempt{Err: err}).FinalError(tx.Rollback())
			continue
		}
		tx.Commit()
	}
	return PublishFlowOutcome{Commits: ledger.Commits(), Events: publisher.Events(), Audit: audit.Entries()}
}
