package eventbus

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_PanicWhenQueueSizeNotPositive(t *testing.T) {
	for _, size := range []int{0, -1} {
		assert.Panics(t, func() { New[int](size) })
	}
}

func TestSubscribe_ValidationAndDuplicate(t *testing.T) {
	bus := New[int](1)
	t.Cleanup(bus.Close)

	_, err := bus.Subscribe(Consumer[int]{Handler: func(context.Context, Envelope[int]) error { return nil }})
	assert.ErrorIs(t, err, ErrInvalidConsumer)

	_, err = bus.Subscribe(Consumer[int]{ID: "a"})
	assert.ErrorIs(t, err, ErrInvalidConsumer)

	first, err := bus.Subscribe(Consumer[int]{ID: "a", Handler: func(context.Context, Envelope[int]) error { return nil }})
	require.NoError(t, err)

	_, err = bus.Subscribe(Consumer[int]{ID: "a", Handler: func(context.Context, Envelope[int]) error { return nil }})
	assert.ErrorIs(t, err, ErrDuplicateConsumer)

	first.Unsubscribe()
}

func TestPublish_DeliversEnvelopeInSequence(t *testing.T) {
	bus := New[int](4)
	got := make(chan Envelope[int], 3)
	_, err := bus.Subscribe(Consumer[int]{
		ID: "consumer",
		Handler: func(_ context.Context, event Envelope[int]) error {
			got <- event
			return nil
		},
	})
	require.NoError(t, err)

	require.NoError(t, bus.Publish(context.Background(), "stream-a", 10))
	require.NoError(t, bus.Publish(context.Background(), "stream-a", 20))
	require.NoError(t, bus.Publish(context.Background(), "stream-a", 30))

	bus.Close()
	close(got)
	var envelopes []Envelope[int]
	for event := range got {
		envelopes = append(envelopes, event)
	}

	require.Len(t, envelopes, 3)
	assert.Equal(t, StreamID("stream-a"), envelopes[0].StreamID)
	assert.Equal(t, []uint64{1, 2, 3}, []uint64{envelopes[0].Sequence, envelopes[1].Sequence, envelopes[2].Sequence})
	assert.Equal(t, []int{10, 20, 30}, []int{envelopes[0].Data, envelopes[1].Data, envelopes[2].Data})
}

func TestPublish_NilAndCanceledContext(t *testing.T) {
	bus := New[int](1)
	t.Cleanup(bus.Close)

	assert.EqualError(t, bus.Publish(nil, "stream", 1), "eventbus: nil context")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	assert.ErrorIs(t, bus.Publish(ctx, "stream", 1), context.Canceled)
}

func TestPublish_AfterClose(t *testing.T) {
	bus := New[int](1)
	bus.Close()

	assert.ErrorIs(t, bus.Publish(context.Background(), "stream", 1), ErrClosed)

	_, err := bus.Subscribe(Consumer[int]{ID: "consumer", Handler: func(context.Context, Envelope[int]) error { return nil }})
	assert.ErrorIs(t, err, ErrClosed)

	bus.Close()
}

func TestHandlerPanic_ReachesOnError(t *testing.T) {
	bus := New[int](2)
	errorsSeen := make(chan error, 1)
	_, err := bus.Subscribe(Consumer[int]{
		ID: "panic-consumer",
		Handler: func(context.Context, Envelope[int]) error {
			panic("boom")
		},
		OnError: func(_ context.Context, _ Envelope[int], err error) {
			errorsSeen <- err
		},
	})
	require.NoError(t, err)

	require.NoError(t, bus.Publish(context.Background(), "stream", 1))
	bus.Close()

	select {
	case err := <-errorsSeen:
		assert.Contains(t, err.Error(), "handler panic: boom")
	default:
		t.Fatal("OnError was not called")
	}
}

func TestUnsubscribeAndWait_DrainsAcceptedEvents(t *testing.T) {
	bus := New[int](4)
	var handled atomic.Int32
	release := make(chan struct{})
	sub, err := bus.Subscribe(Consumer[int]{
		ID: "consumer",
		Handler: func(context.Context, Envelope[int]) error {
			<-release
			handled.Add(1)
			return nil
		},
	})
	require.NoError(t, err)

	require.NoError(t, bus.Publish(context.Background(), "stream", 1))
	close(release)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	require.NoError(t, sub.UnsubscribeAndWait(ctx))
	assert.Equal(t, int32(1), handled.Load())
	bus.Close()
}

func TestUnsubscribeAndWait_ContextTimeout(t *testing.T) {
	bus := New[int](1)
	block := make(chan struct{})
	sub, err := bus.Subscribe(Consumer[int]{
		ID: "consumer",
		Handler: func(context.Context, Envelope[int]) error {
			<-block
			return nil
		},
	})
	require.NoError(t, err)
	require.NoError(t, bus.Publish(context.Background(), "stream", 1))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	assert.ErrorIs(t, sub.UnsubscribeAndWait(ctx), context.DeadlineExceeded)

	close(block)
	sub.UnsubscribeAndWait(context.Background())
	bus.Close()
}

func TestPublish_BlocksWhenConsumerLaneIsFull(t *testing.T) {
	bus := New[int](1)
	block := make(chan struct{})
	_, err := bus.Subscribe(Consumer[int]{
		ID: "consumer",
		Handler: func(context.Context, Envelope[int]) error {
			<-block
			return nil
		},
	})
	require.NoError(t, err)

	require.NoError(t, bus.Publish(context.Background(), "stream", 1))

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	err = bus.Publish(ctx, "stream", 2)
	assert.ErrorIs(t, err, context.DeadlineExceeded)

	close(block)
	bus.Close()
}

func TestPublish_ConcurrentStreamsKeepIndependentSequences(t *testing.T) {
	bus := New[int](16)
	var mu sync.Mutex
	sequences := map[StreamID][]uint64{}
	_, err := bus.Subscribe(Consumer[int]{
		ID: "consumer",
		Handler: func(_ context.Context, event Envelope[int]) error {
			mu.Lock()
			sequences[event.StreamID] = append(sequences[event.StreamID], event.Sequence)
			mu.Unlock()
			return nil
		},
	})
	require.NoError(t, err)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		for _, stream := range []StreamID{"a", "b"} {
			wg.Add(1)
			go func(stream StreamID, value int) {
				defer wg.Done()
				_ = bus.Publish(context.Background(), stream, value)
			}(stream, i)
		}
	}
	wg.Wait()
	bus.Close()

	mu.Lock()
	defer mu.Unlock()
	for _, stream := range []StreamID{"a", "b"} {
		values := sequences[stream]
		require.Len(t, values, 20)
		for i, sequence := range values {
			assert.Equal(t, uint64(i+1), sequence)
		}
	}
}

func TestInvoke_RecoversPanicAndHandlerError(t *testing.T) {
	err := invoke(context.Background(), Envelope[int]{}, func(context.Context, Envelope[int]) error {
		panic("panic")
	})
	assert.EqualError(t, err, "eventbus: handler panic: panic")

	want := errors.New("failed")
	err = invoke(context.Background(), Envelope[int]{}, func(context.Context, Envelope[int]) error {
		return want
	})
	assert.ErrorIs(t, err, want)
}
