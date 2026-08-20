package service

import "errors"

type ModerationPublisher struct {
	attempts int
	events   []string
}

func (p *ModerationPublisher) Publish(key string) error {
	p.attempts++
	p.events = append(p.events, key)
	if p.attempts == 1 {
		return errors.New("publisher unavailable")
	}
	return nil
}

func (p *ModerationPublisher) Events() []string { return append([]string(nil), p.events...) }

type ModerationAudit struct{ entries []string }

func (a *ModerationAudit) Add(status string) { a.entries = append(a.entries, status) }
func (a *ModerationAudit) Entries() []string { return append([]string(nil), a.entries...) }
