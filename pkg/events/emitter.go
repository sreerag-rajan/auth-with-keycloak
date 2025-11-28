package events

import (
	"auth-service/pkg/logger"
	"sync"

	"go.uber.org/zap"
)

type Event struct {
	Name    string
	Payload interface{}
}

type EventHandler func(event Event)

type Emitter interface {
	Emit(name string, payload interface{})
	On(name string, handler EventHandler)
}

type InMemoryEmitter struct {
	handlers map[string][]EventHandler
	mu       sync.RWMutex
}

var GlobalEmitter Emitter

func Init() {
	GlobalEmitter = &InMemoryEmitter{
		handlers: make(map[string][]EventHandler),
	}
}

func (e *InMemoryEmitter) Emit(name string, payload interface{}) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	logger.InfoSystem("Event Emitted", zap.String("event", name))

	if handlers, ok := e.handlers[name]; ok {
		event := Event{Name: name, Payload: payload}
		for _, handler := range handlers {
			go handler(event) // Run handlers asynchronously
		}
	}
}

func (e *InMemoryEmitter) On(name string, handler EventHandler) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.handlers[name] = append(e.handlers[name], handler)
}

// Helper to emit using global emitter
func Emit(name string, payload interface{}) {
	if GlobalEmitter != nil {
		GlobalEmitter.Emit(name, payload)
	}
}

// Helper to subscribe using global emitter
func On(name string, handler EventHandler) {
	if GlobalEmitter != nil {
		GlobalEmitter.On(name, handler)
	}
}
