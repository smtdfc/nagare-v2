package message

// Message type values must stay const so the generated TypeScript union includes them.
//
//go2ts:enum
type MessageType string

type Message interface {
	GetID() string
	GetType() MessageType
	GetInvokeID() string
	SetInvokeID(string)
}
