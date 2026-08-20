package store

type ModerationLedger struct{ commits int }

type ModerationTx struct {
	ledger *ModerationLedger
	closed bool
}

func (l *ModerationLedger) Begin() *ModerationTx { return &ModerationTx{ledger: l} }
func (l *ModerationLedger) Commits() int         { return l.commits }

func (tx *ModerationTx) Commit() {
	if !tx.closed {
		tx.ledger.commits++
		tx.closed = true
	}
}

func (tx *ModerationTx) Rollback() error {
	tx.closed = true
	return nil
}
