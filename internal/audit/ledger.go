package audit

import (
	"sync"

	"github.com/example/anneal-envelope/internal/domain"
)

type Ledger struct {
	mu      sync.RWMutex
	entries []domain.Assessment
}

func NewLedger() *Ledger {
	return &Ledger{}
}

func (l *Ledger) Record(assessment domain.Assessment) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, assessment)
}

func (l *Ledger) Snapshot() []domain.Assessment {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return append([]domain.Assessment(nil), l.entries...)
}
