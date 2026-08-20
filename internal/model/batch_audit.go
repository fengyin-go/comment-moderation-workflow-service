package model

type BatchAudit struct{ States []string }

func (a *BatchAudit) MarkSuccess() { a.States = append(a.States, "success") }
func (a *BatchAudit) MarkFailure() { a.States = append(a.States, "failed") }
