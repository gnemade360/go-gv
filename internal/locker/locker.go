package locker

import "sync"

type Locker interface {
	RLock()
	RUnlock()
	Lock()
	Unlock()
}

type NoopLocker struct{}

func (NoopLocker) RLock()   {}
func (NoopLocker) RUnlock() {}
func (NoopLocker) Lock()    {}
func (NoopLocker) Unlock()  {}

type MutexLocker struct {
	mu sync.RWMutex
}

func (m *MutexLocker) RLock()   { m.mu.RLock() }
func (m *MutexLocker) RUnlock() { m.mu.RUnlock() }
func (m *MutexLocker) Lock()    { m.mu.Lock() }
func (m *MutexLocker) Unlock()  { m.mu.Unlock() }

func NewNoopLocker() NoopLocker {
	return NoopLocker{}
}

func NewMutexLocker() *MutexLocker {
	return &MutexLocker{}
}
