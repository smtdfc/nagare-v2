package hil

import (
	"context"
	"testing"
	"time"

	"github.com/smtdfc/nagare/core/eventbus"
	"github.com/smtdfc/nagare/core/queues"
	"github.com/smtdfc/nagare/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestManager(t *testing.T, timeout time.Duration) (*Manager, *eventbus.EventBus, queues.ConversationMessageQueue) {
	t.Helper()
	bus := eventbus.ProvideEventBus()
	t.Cleanup(bus.Close)
	q := queues.NewConversationMessageQueue()
	t.Cleanup(q.Close)
	m := NewManager(bus, q)
	m.timeout = timeout
	t.Cleanup(m.Close)
	return m, bus, q
}

func popChunk(t *testing.T, q queues.ConversationMessageQueue) queues.ConversationMessageChunk {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	chunk, err := q.Pop(ctx)
	require.NoError(t, err)
	return chunk
}

// Test that a request is approved end-to-end: Request pushes a
// HumanApprovalRequest to the queue and blocks; we read its request id from
// the chunk and publish a matching approval, which unblocks Request.
func TestManager_Request_Approved(t *testing.T) {
	m, _, q := newTestManager(t, 2*time.Second)

	approvalCh := make(chan eventbus.Approval, 1)
	errCh := make(chan error, 1)
	go func() {
		approval, err := m.Request(context.Background(), "session-1", "invoke-1", "do the thing?")
		if err != nil {
			errCh <- err
			return
		}
		approvalCh <- approval
	}()

	// Grab the generated request id from the queue and approve it.
	chunk := popChunk(t, q)
	req, ok := chunk.Chunk.(*message.HumanApprovalRequestMessage)
	require.True(t, ok)
	require.NotEmpty(t, req.RequestID)

	require.NoError(t, m.Respond(context.Background(), eventbus.Approval{RequestID: req.RequestID, Approved: true}))

	select {
	case approval := <-approvalCh:
		assert.True(t, approval.Approved)
	case err := <-errCh:
		t.Fatalf("Request returned unexpected error: %v", err)
	case <-time.After(2 * time.Second):
		t.Fatal("Request did not unblock after approval")
	}
}

func TestManager_Request_Denied(t *testing.T) {
	m, _, q := newTestManager(t, 2*time.Second)

	approvalCh := make(chan eventbus.Approval, 1)
	errCh := make(chan error, 1)
	go func() {
		approval, err := m.Request(context.Background(), "session-1", "invoke-1", "do the thing?")
		if err != nil {
			errCh <- err
			return
		}
		approvalCh <- approval
	}()

	chunk := popChunk(t, q)
	req := chunk.Chunk.(*message.HumanApprovalRequestMessage)
	require.NoError(t, m.Respond(context.Background(), eventbus.Approval{RequestID: req.RequestID, Approved: false}))

	select {
	case approval := <-approvalCh:
		assert.False(t, approval.Approved)
	case <-errCh:
		t.Fatal("Request should return the (denied) approval, not an error")
	case <-time.After(2 * time.Second):
		t.Fatal("Request did not unblock after denial")
	}
}

func TestManager_Request_TimesOut(t *testing.T) {
	m, _, _ := newTestManager(t, 50*time.Millisecond)

	approval, err := m.Request(context.Background(), "session-1", "invoke-1", "do it?")
	require.ErrorIs(t, err, ErrApprovalTimeout)
	assert.Equal(t, eventbus.Approval{}, approval)
}

func TestManager_Request_CancelledContext(t *testing.T) {
	m, _, _ := newTestManager(t, 5*time.Second)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()

	_, err := m.Request(ctx, "session-1", "invoke-1", "do it?")
	require.ErrorIs(t, err, context.Canceled)
}

func TestContext_Request_UnavailableManager(t *testing.T) {
	// No manager in the context -> ErrApprovalUnavailable.
	_, err := Request(context.Background(), "do it?")
	require.ErrorIs(t, err, ErrApprovalUnavailable)
}

// TestContext_Request_DeniedAction drives `Request(ctx, ...)` with a manager
// in the context: the underlying approval is denied, so the wrapper must
// translate the denial into ErrActionDenied.
func TestContext_Request_DeniedAction(t *testing.T) {
	m, _, q := newTestManager(t, 2*time.Second)
	ctx := WithManager(context.Background(), m, "session-1", "invoke-1")

	done := make(chan error, 1)
	go func() {
		_, err := Request(ctx, "sensitive op?")
		done <- err
	}()

	chunk := popChunk(t, q)
	req := chunk.Chunk.(*message.HumanApprovalRequestMessage)
	require.NotEmpty(t, req.RequestID)
	require.NoError(t, m.Respond(context.Background(), eventbus.Approval{RequestID: req.RequestID, Approved: false}))

	select {
	case err := <-done:
		assert.ErrorIs(t, err, ErrActionDenied)
	case <-time.After(2 * time.Second):
		t.Fatal("Request did not return after the denial was dispatched")
	}
}
