package conversation

import (
	"context"
	"sync"
	"time"

	apperrors "github.com/smtdfc/nagare/core/errors"
)

type Invocation struct {
	ID        string
	SessionID string
	Context   context.Context
	StartedAt time.Time
	Cancel    context.CancelFunc
}
type InvocationRegistry struct {
	mu    sync.Mutex
	items map[string]*Invocation
}

func (r *InvocationRegistry) Start(parent context.Context, id, sessionID string) (*Invocation, error) {
	ctx, cancelFn := context.WithCancel(parent)

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exist := r.items[id]; exist {
		cancelFn()
		return nil, apperrors.ErrConversationProcessing
	}

	invocation := &Invocation{
		ID:        id,
		SessionID: sessionID,
		Context:   ctx,
		StartedAt: time.Now(),
		Cancel:    cancelFn,
	}
	r.items[id] = invocation

	return invocation, nil
}

func (r *InvocationRegistry) Cancel(id, sessionID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	invocation, exist := r.items[id]
	if !exist || invocation.SessionID != sessionID {
		return false
	}

	invocation.Cancel()
	return true
}

func (r *InvocationRegistry) Finish(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	invocation, exist := r.items[id]
	if !exist {
		return
	}

	invocation.Cancel()
	delete(r.items, id)
}

func (r *InvocationRegistry) FinishInvocation(invocation *Invocation) {
	if invocation == nil {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.items[invocation.ID] != invocation {
		return
	}

	invocation.Cancel()
	delete(r.items, invocation.ID)
}

// @Injectable
func NewInvocationRegistry() *InvocationRegistry {
	return &InvocationRegistry{
		items: make(map[string]*Invocation),
	}
}
