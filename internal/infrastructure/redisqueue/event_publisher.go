package redisqueue

import (
	"context"

	"github.com/LiddleChild/event-soucing/internal/application"
	"github.com/LiddleChild/event-soucing/internal/domain"
)

var _ application.EventPublisher = (*EventPublisher)(nil)

type EventPublisher struct {
	client *Publisher
}

func NewEventPublisher(client *Publisher) *EventPublisher {
	return &EventPublisher{
		client: client,
	}
}

func (p *EventPublisher) Publish(ctx context.Context, event domain.Event) error {
	task, err := toEventTask(event)
	if err != nil {
		return err
	}

	_, err = p.client.Enqueue(task)
	return err
}
