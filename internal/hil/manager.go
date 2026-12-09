package hil

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/smtdfc/nagare/core/eventbus"
	"github.com/smtdfc/nagare/core/queues"
	libeventbus "github.com/smtdfc/nagare/pkgs/eventbus"
	"github.com/smtdfc/nagare/pkgs/message"
)

var ErrApprovalTimeout = errors.New("hil: approval timed out")

const defaultTimeout = 5 * time.Minute

type Manager struct {
	eventBus *eventbus.EventBus
	queue    queues.ConversationMessageQueue
	timeout  time.Duration

	mu        sync.Mutex
	pending   map[string]chan eventbus.Approval
	startOnce sync.Once
	startErr  error
	sub       *libeventbus.Subscription
}

func (m *Manager) startWorker() error {
	m.startOnce.Do(func() {
		m.sub, m.startErr = m.eventBus.Subscribe(eventbus.ApprovalEvent, m.dispatch)
	})
	return m.startErr
}

func (m *Manager) dispatch(payload any) {
	var approval eventbus.Approval
	switch value := payload.(type) {
	case eventbus.Approval:
		approval = value
	case *eventbus.Approval:
		if value == nil {
			return
		}
		approval = *value
	default:
		return
	}

	m.mu.Lock()
	ch := m.pending[approval.RequestID]
	m.mu.Unlock()
	if ch == nil {
		return
	}

	select {
	case ch <- approval:
	default:
	}
}

func (m *Manager) Request(
	ctx context.Context,
	sessionID string,
	invokeID string,
	prompt string,
) (eventbus.Approval, error) {
	if err := m.startWorker(); err != nil {
		return eventbus.Approval{}, err
	}

	requestID := uuid.NewString()
	result := make(chan eventbus.Approval, 1)

	m.mu.Lock()
	m.pending[requestID] = result
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.pending, requestID)
		m.mu.Unlock()
	}()

	request := message.NewHumanApprovalRequestMessage(requestID, prompt)
	request.SetInvokeID(invokeID)

	if err := m.queue.Push(ctx, queues.ConversationMessageChunk{
		InvokeID:  invokeID,
		SessionID: sessionID,
		Role:      eventbus.ConversationRoleUser,
		Chunk:     request,
	}); err != nil {
		return eventbus.Approval{}, err
	}

	timer := time.NewTimer(m.timeout)
	defer timer.Stop()

	select {
	case approval := <-result:
		return approval, nil
	case <-timer.C:
		return eventbus.Approval{}, ErrApprovalTimeout
	case <-ctx.Done():
		return eventbus.Approval{}, ctx.Err()
	}
}

func (m *Manager) Respond(_ context.Context, approval eventbus.Approval) error {
	return m.eventBus.Publish(eventbus.ApprovalEvent, approval)
}

func (m *Manager) Close() {
	if m.sub != nil {
		m.sub.Unsubscribe()
	}
	m.mu.Lock()
	m.pending = make(map[string]chan eventbus.Approval)
	m.mu.Unlock()
}

// @Injectable
func NewManager(
	eventBus *eventbus.EventBus,
	queue queues.ConversationMessageQueue,

) *Manager {
	ttl := defaultTimeout

	return &Manager{
		eventBus: eventBus,
		queue:    queue,
		timeout:  ttl,
		pending:  make(map[string]chan eventbus.Approval),
	}
}
