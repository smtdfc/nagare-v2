package eventbus

import "github.com/smtdfc/nagare/pkgs/eventbus"

type EventBus struct {
	*eventbus.Bus
}

// @Injectable
func ProvideEventBus() *EventBus {
	return &EventBus{Bus: eventbus.New()}
}
