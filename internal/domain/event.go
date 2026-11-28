package domain

import "time"

type Event interface {
	AggregateID() string
	Name() string
	OccurredAt() time.Time
}
