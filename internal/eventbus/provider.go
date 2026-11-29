package eventbus

import "github.com/smtdfc/nagare/pkgs/eventbus"

const eventBusQueueSize = 128

// @Injectable
func ProvideEventBus() *eventbus.Bus[AnyPayload] {
	bus := eventbus.New[AnyPayload](eventBusQueueSize)
	return bus
}
