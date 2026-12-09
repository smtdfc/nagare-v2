package message

import "github.com/google/uuid"

const Reasoning MessageType = "Reasoning"

type ReasoningMessage struct {
	ID       string      `json:"id"`
	InvokeID string      `json:"invoke_id"`
	Type     MessageType `json:"type" go2ts:"value='Reasoning'"`
	Content  string      `json:"content"`
}

func (r *ReasoningMessage) GetID() string {
	return r.ID
}

func (r *ReasoningMessage) GetType() MessageType {
	return r.Type
}

func (r *ReasoningMessage) GetInvokeID() string {
	return r.InvokeID
}

func (r *ReasoningMessage) SetInvokeID(s string) {
	r.InvokeID = s
}

func NewReasoningMessage(content string) *ReasoningMessage {
	return &ReasoningMessage{
		ID:       uuid.New().String(),
		InvokeID: "",
		Type:     Reasoning,
		Content:  content,
	}
}
