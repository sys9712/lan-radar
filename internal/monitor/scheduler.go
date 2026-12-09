package monitor

import (
	"sync"
	"time"
)

// Scheduler triggers periodic background scans at a configurable minute interval.
type Scheduler struct {
	mu          sync.Mutex
	intervalMin int
	stopCh      chan struct{}
	nextScanAt  int64
	onTick      func()
}

// NewScheduler creates a scheduler that invokes onTick on each interval.
func NewScheduler(onTick func()) *Scheduler {
	return &Scheduler{onTick: onTick}
}

// SetInterval updates the schedule interval in minutes (0 disables automatic scanning).
func (s *Scheduler) SetInterval(minutes int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.stopCh != nil {
		close(s.stopCh)
		s.stopCh = nil
	}
	s.intervalMin = minutes
	s.nextScanAt = 0

	if minutes <= 0 {
		return
	}

	dur := time.Duration(minutes) * time.Minute
	s.nextScanAt = time.Now().Add(dur).UnixMilli()
	stopCh := make(chan struct{})
	s.stopCh = stopCh

	go func(ch chan struct{}, d time.Duration) {
		ticker := time.NewTicker(d)
		defer ticker.Stop()
		for {
			select {
			case <-ch:
				return
			case <-ticker.C:
				s.mu.Lock()
				s.nextScanAt = time.Now().Add(d).UnixMilli()
				s.mu.Unlock()
				if s.onTick != nil {
					s.onTick()
				}
			}
		}
	}(stopCh, dur)
}

// NextScanAt returns the Unix millisecond timestamp of the next scheduled scan (0 if disabled).
func (s *Scheduler) NextScanAt() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.nextScanAt
}

// Stop halts any active scheduled ticker.
func (s *Scheduler) Stop() {
	s.SetInterval(0)
}
