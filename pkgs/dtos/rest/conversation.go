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

type Conversation struct {
	Session  *Session          `json:"session"`
	Messages []message.Message `json:"messages"`
}

type GetHistoryResponse struct {
	Conversation *Conversation `json:"conversation"`
}
