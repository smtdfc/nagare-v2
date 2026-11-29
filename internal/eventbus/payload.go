package eventbus

type Payload[T any] struct {
	Data T
}

type AnyPayload = Payload[any]
