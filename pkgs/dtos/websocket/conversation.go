package websocket

import "github.com/smtdfc/nagare/pkgs/message"

const (
	ListenConversation        Event = "conversation:listen"
	ListenConversationSuccess Event = "conversation:listen:success"
	ListenConversationError   Event = "conversation:listen:error"
	ConversationMessage       Event = "conversation:message"
)

type ListenConversationPayload struct {
	SessionID string `json:"session_id"`
}

type ListenConversationErrorPayload struct {
	Cause string `json:"cause"`
}

type ConversationMessagePayload struct {
	Message message.Message `json:"message"`
}
