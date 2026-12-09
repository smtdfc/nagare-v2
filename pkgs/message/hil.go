package message

import "github.com/google/uuid"

const HumanApprovalRequest MessageType = "HumanApprovalRequest"

type HumanApprovalRequestMessage struct {
	ID        string      `json:"id"`
	InvokeID  string      `json:"invoke_id"`
	Type      MessageType `json:"type" go2ts:"value='HumanApprovalRequest'"`
	RequestID string      `json:"request_id"`
	Prompt    string      `json:"prompt"`
}

// GetID implements [Message].
func (h *HumanApprovalRequestMessage) GetID() string {
	return h.ID
}

// GetInvokeID implements [Message].
func (h *HumanApprovalRequestMessage) GetInvokeID() string {
	return h.InvokeID
}

// GetType implements [Message].
func (h *HumanApprovalRequestMessage) GetType() MessageType {
	return h.Type
}

// SetInvokeID implements [Message].
func (h *HumanApprovalRequestMessage) SetInvokeID(id string) {
	h.InvokeID = id
}

func NewHumanApprovalRequestMessage(requestID, prompt string) *HumanApprovalRequestMessage {
	return &HumanApprovalRequestMessage{
		ID:        uuid.New().String(),
		InvokeID:  "",
		Type:      HumanApprovalRequest,
		RequestID: requestID,
		Prompt:    prompt,
	}
}
