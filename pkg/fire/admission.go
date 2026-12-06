package fire

import (
	"context"
	"runtime"
	"slices"
	"sync"
)

type slotPool struct {
	mu       sync.Mutex
	inFlight int
	waiters  []chan struct{}
}

var slots slotPool

func slotLimit() int {
	return max(2, runtime.GOMAXPROCS(0)/2)
}

func (p *slotPool) releaseLocked() {
	p.inFlight--
	p.wakeLocked()
}

func (p *slotPool) wakeLocked() {
	limit := slotLimit()
	for p.inFlight < limit && len(p.waiters) > 0 {
		ch := p.waiters[0]
		p.waiters[0] = nil
		p.waiters = p.waiters[1:]
		p.inFlight++
		close(ch)
	}
	if len(p.waiters) == 0 {
		p.waiters = nil
	}
}

func (p *slotPool) release() {
	p.mu.Lock()
	p.releaseLocked()
	p.mu.Unlock()
}

// Acquire waits for the process-wide FIRE computation capacity, shared by web,
// API and MCP handlers. It permits max(2, GOMAXPROCS/2) concurrent computations,
// reading GOMAXPROCS dynamically so cgroup CPU quota adjustments (Go 1.25+)
// and runtime changes take effect without restarting.
// A page submits many sections at once: waiting is cancellable, never rejected
// because a fixed waiting room is full. On success call the returned release
// function exactly once. On cancellation it returns the context's error.
func Acquire(ctx context.Context) (release func(), err error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	slots.mu.Lock()
	if slots.inFlight < slotLimit() && len(slots.waiters) == 0 {
		slots.inFlight++
		slots.mu.Unlock()
		var once sync.Once
		return func() { once.Do(slots.release) }, nil
	}
	ch := make(chan struct{})
	slots.waiters = append(slots.waiters, ch)
	slots.mu.Unlock()

	select {
	case <-ch:
		if err := ctx.Err(); err != nil {
			slots.release()
			return nil, err
		}
		var once sync.Once
		return func() { once.Do(slots.release) }, nil
	case <-ctx.Done():
		slots.mu.Lock()
		if idx := slices.Index(slots.waiters, ch); idx >= 0 {
			slots.waiters = slices.Delete(slots.waiters, idx, idx+1)
			if len(slots.waiters) == 0 {
				slots.waiters = nil
			}
			slots.mu.Unlock()
			return nil, ctx.Err()
		}
		// Another caller already handed a slot to ch before we locked.
		slots.releaseLocked()
		slots.mu.Unlock()
		return nil, ctx.Err()
	}
}
