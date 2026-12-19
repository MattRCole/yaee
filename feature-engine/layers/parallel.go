// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"runtime"
	"sync"
)

// parallelChunk is the number of indexes handed to a goroutine at a time.
const parallelChunk = 4096

// parallelRange calls fn(lo, hi) for consecutive half-open ranges that
// together cover [0, n), from several goroutines at once.
//
// The result is repeatable only if fn obeys the project's rule: each output
// value depends on read-only input and on its own index alone, and fn(lo, hi)
// writes nothing outside indexes lo to hi-1. fn must not draw random numbers
// from a source shared between calls.
func parallelRange(n int, fn func(lo, hi int)) {
	var (
		mu   sync.Mutex
		next int
		wg   sync.WaitGroup
	)
	workers := min(runtime.GOMAXPROCS(0), (n+parallelChunk-1)/parallelChunk)
	for range workers {
		wg.Go(func() {
			for {
				mu.Lock()
				lo := next
				next = min(n, lo+parallelChunk)
				hi := next
				mu.Unlock()
				if lo >= hi {
					return
				}
				fn(lo, hi)
			}
		})
	}
	wg.Wait()
}
