package eventbus

import "github.com/smtdfc/nagare/pkgs/message"

type Payload struct {
	Data any
}

type ConversationRole = string

const (
	ConversationRoleUser   ConversationRole = "user"
	ConversationRolePlugin ConversationRole = "plugin"
)

const SendConversationMessageEvent = "eventbus:conversation:send"

type SendConversationMessage struct {
	InvokeID  string
	SessionID string
	Role      ConversationRole
	Message   []message.Message
}
