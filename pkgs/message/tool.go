package message

import "github.com/google/uuid"

var (
	ToolCall       MessageType = "ToolCall"
	ToolCallResult MessageType = "ToolCallResult"
)

type ToolCallMessage struct {
	ID       string      `json:"id"`
	InvokeID string      `json:"invoke_id"`
	Type     MessageType `json:"type"`

	CallID       string `json:"call_id"`
	Name         string `json:"name"`
	RawArguments string `json:"raw_arguments"`
}

func (t *ToolCallMessage) GetID() string {
	return t.ID
}

func (t *ToolCallMessage) GetType() MessageType {
	return t.Type
}

func (t *ToolCallMessage) GetInvokeID() string {
	return t.InvokeID
}

func (t *ToolCallMessage) SetInvokeID(s string) {
	t.InvokeID = s
}

func NewToolCallMessage(callID, name, rawArgs string) *ToolCallMessage {
	return &ToolCallMessage{
		ID:       uuid.New().String(),
		InvokeID: "",
		Type:     ToolCall,

		CallID:       callID,
		Name:         name,
		RawArguments: rawArgs,
	}
}

type ToolCallResultMessage struct {
	ID       string      `json:"id"`
	InvokeID string      `json:"invoke_id"`
	Type     MessageType `json:"type"`

	CallID  string `json:"call_id"`
	Name    string `json:"name"`
	Result  string `json:"result"`
	IsError bool   `json:"is_error"`
}

func (t *ToolCallResultMessage) GetID() string {
	return t.ID
}

func (t *ToolCallResultMessage) GetType() MessageType {
	return t.Type
}

func (t *ToolCallResultMessage) GetInvokeID() string {
	return t.InvokeID
}

func (t *ToolCallResultMessage) SetInvokeID(id string) {
	t.InvokeID = id
}

func NewToolCallResultMessage(callID, name, result string, isError bool) *ToolCallResultMessage {
	return &ToolCallResultMessage{
		ID:       uuid.New().String(),
		InvokeID: "",
		Type:     ToolCallResult,

		CallID:  callID,
		Name:    name,
		Result:  result,
		IsError: isError,
	}
}
