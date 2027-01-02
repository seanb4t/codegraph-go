package indexer

import (
	"os"
	"runtime/debug"
	"sync"
)

// indexGCPercent is the target of the garbage collector while a full index
// or a sync runs. A lower target collects more often, for a smaller heap.
const indexGCPercent = 25

// gcTarget counts the runs that hold the target of the garbage collector at
// indexGCPercent. The target is a setting of the process, and two runs can
// overlap in one process.
var gcTarget struct {
	sync.Mutex
	holders int
	// old is the target from before the first holder.
	old int
}

// lowerGCTarget sets the target of the garbage collector to indexGCPercent
// for a run, which calls restore when it ends. The last run that ends sets
// the target from before the first one back. A second call of restore does
// nothing. When GOGC is set and not empty, the user decides the target, and
// lowerGCTarget changes nothing.
func lowerGCTarget() (restore func()) {
	if os.Getenv("GOGC") != "" {
		return func() {}
	}
	gcTarget.Lock()
	defer gcTarget.Unlock()
	if gcTarget.holders == 0 {
		gcTarget.old = debug.SetGCPercent(indexGCPercent)
	}
	gcTarget.holders++
	return sync.OnceFunc(func() {
		gcTarget.Lock()
		defer gcTarget.Unlock()
		gcTarget.holders--
		if gcTarget.holders == 0 {
			debug.SetGCPercent(gcTarget.old)
		}
	})
}
