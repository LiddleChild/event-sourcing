package domain

import "time"

type Event interface {
	AggregateType() string
	AggregateID() string
	Name() string
	OccurredAt() time.Time
}
