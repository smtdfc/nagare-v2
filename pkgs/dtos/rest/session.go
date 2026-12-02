package rest

type SessionType string

const (
	SessionTypeUser   SessionType = "user"
	SessionTypePlugin SessionType = "plugin"
)

type Session struct {
	ID       string      `json:"id"`
	Title    string      `json:"title"`
	Type     SessionType `json:"type"`
	PluginID string      `json:"plugin_id,omitempty"`

	CurrentModel      string `json:"current_model,omitempty"`
	CurrentProviderID string `json:"current_provider_id,omitempty"`
}

type SessionCreate struct {
	Title             string `json:"title"`
	CurrentModel      string `json:"current_model,omitempty"`
	CurrentProviderID string `json:"current_provider_id,omitempty"`
}

type SessionUpdate struct {
	Title             string `json:"title"`
	CurrentModel      string `json:"current_model,omitempty"`
	CurrentProviderID string `json:"current_provider_id,omitempty"`
}

// Create session
const (
	CreateSessionEndpoint = "/api/v1/sessions"
	CreateSessionMethod   = POST
)

type CreateSessionRequest struct {
	Session SessionCreate `json:"session"`
}

type CreateSessionResponse struct {
	Session *Session `json:"session"`
}

// Get session
const (
	GetSessionEndpoint = "/api/v1/sessions/:id"
	GetSessionMethod   = GET
)

type GetSessionRequest struct {
	ID string `json:"-"`
}

type GetSessionResponse struct {
	Session *Session `json:"session"`
}

// List sessions
const (
	ListSessionsEndpoint = "/api/v1/sessions"
	ListSessionsMethod   = GET
)

type ListSessionsResponse struct {
	Sessions []*Session `json:"sessions"`
}

// Update session
const (
	UpdateSessionEndpoint = "/api/v1/sessions/:id"
	UpdateSessionMethod   = PUT
)

type UpdateSessionRequest struct {
	ID      string        `json:"-"`
	Session SessionUpdate `json:"session"`
}

type UpdateSessionResponse struct {
	Session *Session `json:"session"`
}

// Delete session
const (
	DeleteSessionEndpoint = "/api/v1/sessions/:id"
	DeleteSessionMethod   = DELETE
)

type DeleteSessionRequest struct {
	ID string `json:"id"`
}

type DeleteSessionResponse struct {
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
