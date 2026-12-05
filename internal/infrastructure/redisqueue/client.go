package redisqueue

import (
	"github.com/hibiken/asynq"
)

type Publisher struct {
	*asynq.Client
}

type Consumer struct {
	*asynq.Server
}

func NewPublisher(addr string) *Publisher {
	return &Publisher{
		Client: asynq.NewClient(asynq.RedisClientOpt{
			Addr: addr,
		}),
	}
}

func NewConsumer(addr string) *Consumer {
	return &Consumer{
		Server: asynq.NewServer(
			asynq.RedisClientOpt{
				Addr: addr,
			},
			asynq.Config{
				Concurrency: 1,
			},
		),
	}
}
