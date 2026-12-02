package queues

import (
	"github.com/smtdfc/nagare/pkgs/message"
	"github.com/smtdfc/nagare/pkgs/queue"
)

const chunkQueueSize = 1024

type ConversationMessageChunk struct {
	InvokeID  string
	SessionID string
	Role      string
	Chunk     message.Message
}

type ConversationMessageQueue = *queue.Queue[ConversationMessageChunk]

// @Injectable
func NewConversationMessageQueue() ConversationMessageQueue {
	return queue.New[ConversationMessageChunk](chunkQueueSize)
}
