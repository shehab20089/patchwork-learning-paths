package coach

import (
	"context"
	"errors"
	"sync/atomic"
)

// ErrSwitchedOff is the error of a model call that a Switch made fail.
var ErrSwitchedOff = errors.New("coach: the call was made to fail for the demo")

// Switch is a Model that passes every question on to another Model, until
// it is told to fail. The demo uses it to show what the product does when
// the AI is down, without pulling a network cable.
type Switch struct {
	next Model
	// fails counts the calls that still have to fail. atomic.Int32 can be
	// changed from many goroutines without a lock.
	fails atomic.Int32
}

// NewSwitch returns a Switch in front of next.
func NewSwitch(next Model) *Switch {
	return &Switch{next: next}
}

// FailNext makes the next n calls fail. It replaces an earlier count.
func (s *Switch) FailNext(n int) {
	s.fails.Store(int32(max(n, 0)))
}

// Ask fails if a failure is due, and asks the real model otherwise.
func (s *Switch) Ask(ctx context.Context, q Question) (string, error) {
	for {
		left := s.fails.Load()
		if left <= 0 {
			return s.next.Ask(ctx, q)
		}
		// CompareAndSwap changes the count only if nobody else changed it
		// in between. If somebody did, look again.
		if s.fails.CompareAndSwap(left, left-1) {
			return "", ErrSwitchedOff
		}
	}
}
