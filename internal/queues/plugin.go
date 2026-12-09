package queues

import (
	"github.com/smtdfc/nagare/pkgs/message"
	"github.com/smtdfc/nagare/pkgs/queue"
)

const pluginMessageQueueSize = 512

type PluginConversationChunk struct {
	InvokeID  string
	SessionID string
	ChannelID string
	PluginID  string
	Role      string
	Chunk     message.Message
}

type PluginMessageQueue = *queue.Queue[PluginConversationChunk]

// @Injectable
func NewPluginMessageQueue() PluginMessageQueue {
	return queue.New[PluginConversationChunk](pluginMessageQueueSize)
}
