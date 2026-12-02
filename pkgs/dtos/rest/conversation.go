package rest

import "github.com/smtdfc/nagare/pkgs/message"

// Get user conversation history
const (
	GetHistoryEndpoint = "/api/v1/sessions/:id/history"
	GetHistoryMethod   = GET
)

type GetHistoryRequest struct {
	ID     string  `json:"id"`
	Cursor *string `json:"cursor,omitempty"`
}

type GetHistoryResponse struct {
	Messages []message.Message `json:"messages"`
}

// Send message
const (
	SendMessageEndpoint = "/api/v1/sessions/:id/send"
	SendMessageMethod   = POST
)

type InputMessage struct {
	Text string `json:"text"`
}

type SendMessageRequest struct {
	ID      string       `json:"-"`
	Message InputMessage `json:"message"`
}

type SendMessageResponse struct {
	InvokeID string `json:"invoke_id"`
}
