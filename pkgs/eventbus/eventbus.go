package eventbus

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	ErrClosed            = errors.New("eventbus: closed")
	ErrDuplicateConsumer = errors.New("eventbus: duplicate consumer")
	ErrInvalidConsumer   = errors.New("eventbus: invalid consumer")
)

type StreamID string

type Envelope[T any] struct {
	StreamID StreamID
	Sequence uint64
	Data     T
}

type Handler[T any] func(
	context.Context,
	Envelope[T],
) error

type ErrorHandler[T any] func(
	context.Context,
	Envelope[T],
	error,
)

type Consumer[T any] struct {
	ID      string
	Handler Handler[T]
	OnError ErrorHandler[T]
}

type lane[T any] struct {
	queue chan queued[T]
	slots chan struct{}
	done  chan struct{}
}

type queued[T any] struct {
	ctx   context.Context
	event Envelope[T]
}

func newLane[T any](
	size int,
	consumer Consumer[T],
) *lane[T] {
	l := &lane[T]{
		queue: make(chan queued[T], size),
		slots: make(chan struct{}, size),
		done:  make(chan struct{}),
	}

	go l.run(consumer)
	return l
}

func (l *lane[T]) run(c Consumer[T]) {
	defer close(l.done)

	for item := range l.queue {
		err := invoke(item.ctx, item.event, c.Handler)

		if err != nil && c.OnError != nil {
			func() {
				defer func() { _ = recover() }()
				c.OnError(item.ctx, item.event, err)
			}()
		}

		<-l.slots
	}
}

func invoke[T any](
	ctx context.Context,
	event Envelope[T],
	handler Handler[T],
) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("eventbus: handler panic: %v", v)
		}
	}()

	return handler(ctx, event)
}

type streamState struct {
	submitMu sync.Mutex
	next     uint64
}

type Subscription[T any] struct {
	bus      *Bus[T]
	consumer Consumer[T]

	mu        sync.Mutex
	active    bool
	inflight  int
	finalized bool

	lanes   map[StreamID]*lane[T]
	drained chan struct{}
}

func (s *Subscription[T]) ID() string {
	return s.consumer.ID
}

func (s *Subscription[T]) Unsubscribe() {
	if s == nil || s.bus == nil {
		return
	}
	s.bus.unsubscribe(s)
}

func (s *Subscription[T]) UnsubscribeAndWait(
	ctx context.Context,
) error {
	if s == nil || s.bus == nil {
		return nil
	}
	if ctx == nil {
		return errors.New("eventbus: nil context")
	}

	s.bus.unsubscribe(s)

	select {
	case <-s.drained:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Subscription[T]) beginPublish(
	streamID StreamID,
) (*lane[T], bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.active {
		return nil, false
	}

	l := s.lanes[streamID]

	if l == nil {
		l = newLane(s.bus.queueSize, s.consumer)
		s.lanes[streamID] = l
	}

	s.inflight++
	return l, true
}

func (s *Subscription[T]) endPublish() {
	s.mu.Lock()

	s.inflight--

	lanes, finalize := s.finalizeLocked()

	s.mu.Unlock()

	if finalize {
		s.finish(lanes)
	}
}

func (s *Subscription[T]) deactivate() {
	s.mu.Lock()

	s.active = false

	lanes, finalize := s.finalizeLocked()

	s.mu.Unlock()

	if finalize {
		s.finish(lanes)
	}
}

func (s *Subscription[T]) finalizeLocked() (
	[]*lane[T],
	bool,
) {
	if s.active || s.inflight != 0 || s.finalized {
		return nil, false
	}

	s.finalized = true

	lanes := make([]*lane[T], 0, len(s.lanes))

	for _, l := range s.lanes {
		lanes = append(lanes, l)
	}

	return lanes, true
}

func (s *Subscription[T]) finish(lanes []*lane[T]) {
	for _, l := range lanes {
		close(l.queue)
	}

	go func() {
		for _, l := range lanes {
			<-l.done
		}

		close(s.drained)
	}()
}

type Bus[T any] struct {
	mu sync.Mutex

	consumers map[string]*Subscription[T]
	streams   map[StreamID]*streamState

	queueSize int
	closed    bool

	publishWG sync.WaitGroup
	closeDone chan struct{}
}

func New[T any](queueSize int) *Bus[T] {
	if queueSize < 1 {
		panic("eventbus: queueSize must be positive")
	}

	return &Bus[T]{
		consumers: make(map[string]*Subscription[T]),
		streams:   make(map[StreamID]*streamState),
		queueSize: queueSize,
		closeDone: make(chan struct{}),
	}
}

func (b *Bus[T]) Subscribe(
	consumer Consumer[T],
) (*Subscription[T], error) {
	if consumer.ID == "" || consumer.Handler == nil {
		return nil, ErrInvalidConsumer
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	if b.closed {
		return nil, ErrClosed
	}

	if _, exists := b.consumers[consumer.ID]; exists {
		return nil, ErrDuplicateConsumer
	}

	sub := &Subscription[T]{
		bus:      b,
		consumer: consumer,
		active:   true,
		lanes:    make(map[StreamID]*lane[T]),
		drained:  make(chan struct{}),
	}

	b.consumers[consumer.ID] = sub

	return sub, nil
}

func (b *Bus[T]) unsubscribe(sub *Subscription[T]) {
	b.mu.Lock()

	if b.consumers[sub.consumer.ID] == sub {
		delete(b.consumers, sub.consumer.ID)
	}

	sub.deactivate()

	b.mu.Unlock()
}

func (b *Bus[T]) Publish(
	ctx context.Context,
	streamID StreamID,
	data T,
) error {
	if ctx == nil {
		return errors.New("eventbus: nil context")
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	// Register this publisher against shutdown.
	b.mu.Lock()

	if b.closed {
		b.mu.Unlock()
		return ErrClosed
	}

	b.publishWG.Add(1)

	st := b.streams[streamID]

	if st == nil {
		st = &streamState{}
		b.streams[streamID] = st
	}

	b.mu.Unlock()

	defer b.publishWG.Done()

	// Serialize publishers within this stream.
	st.submitMu.Lock()
	defer st.submitMu.Unlock()

	b.mu.Lock()

	if b.closed {
		b.mu.Unlock()
		return ErrClosed
	}

	targets := make([]*lane[T], 0, len(b.consumers))
	subs := make([]*Subscription[T], 0, len(b.consumers))

	for _, sub := range b.consumers {
		l, ok := sub.beginPublish(streamID)
		if !ok {
			continue
		}

		subs = append(subs, sub)
		targets = append(targets, l)
	}

	b.mu.Unlock()

	// Reserve capacity in every consumer before committing.
	reserved := 0

	for _, l := range targets {
		if err := ctx.Err(); err != nil {
			release(targets[:reserved])

			for _, sub := range subs {
				sub.endPublish()
			}

			return err
		}

		select {
		case l.slots <- struct{}{}:
			reserved++

		case <-ctx.Done():
			release(targets[:reserved])

			for _, sub := range subs {
				sub.endPublish()
			}

			return ctx.Err()
		}
	}

	if err := ctx.Err(); err != nil {
		release(targets)

		for _, sub := range subs {
			sub.endPublish()
		}

		return err
	}

	sequence := st.next + 1

	event := Envelope[T]{
		StreamID: streamID,
		Sequence: sequence,
		Data:     data,
	}

	// Admission is now guaranteed for every target.
	// Use a detached context so cancellation after acceptance
	// cannot silently discard an already accepted event.
	item := queued[T]{
		ctx:   context.WithoutCancel(ctx),
		event: event,
	}

	for _, l := range targets {
		l.queue <- item
	}

	st.next = sequence

	for _, sub := range subs {
		sub.endPublish()
	}

	return nil
}

func release[T any](lanes []*lane[T]) {
	for _, l := range lanes {
		<-l.slots
	}
}

// Close rejects new publications, then drains all accepted events.
func (b *Bus[T]) Close() {
	b.mu.Lock()

	if b.closed {
		done := b.closeDone
		b.mu.Unlock()
		<-done
		return
	}

	b.closed = true

	subs := make([]*Subscription[T], 0, len(b.consumers))

	for _, sub := range b.consumers {
		subs = append(subs, sub)
		sub.deactivate()
	}

	b.consumers = make(map[string]*Subscription[T])

	b.mu.Unlock()

	// Wait for publishers that passed the initial closed check.
	b.publishWG.Wait()

	// Wait for all accepted events to finish processing.
	for _, sub := range subs {
		<-sub.drained
	}

	close(b.closeDone)
}
