// Package lockwait holds the wait between two attempts of the lock retry
// of package graphstore. It is a package of its own so that a test of any
// package can replace the wait. A test that holds a store lock to the end
// of the retry otherwise sleeps for the whole retry budget.
package lockwait

import (
	"sync/atomic"
	"time"
)

var replaced atomic.Pointer[func(time.Duration)]

// Sleep waits for d between two attempts of the lock retry.
func Sleep(d time.Duration) {
	if f := replaced.Load(); f != nil {
		(*f)(d)
		return
	}
	time.Sleep(d)
}

// Replace makes Sleep call f and not sleep. The function it returns puts
// back the wait that Replace found. Only tests call Replace.
func Replace(f func(time.Duration)) (restore func()) {
	prev := replaced.Swap(&f)
	return func() { replaced.Store(prev) }
}
