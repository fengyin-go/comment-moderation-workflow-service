package store

type GatewayAttemptStore struct{ pending, writes int }

func (s *GatewayAttemptStore) Stage()        { s.pending++ }
func (s *GatewayAttemptStore) Commit(string) { s.writes += s.pending * 2; s.pending = 0 }
func (s *GatewayAttemptStore) Rollback()     { s.pending = 0 }
func (s *GatewayAttemptStore) Writes() int   { return s.writes }
