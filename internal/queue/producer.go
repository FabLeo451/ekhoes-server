package queue

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
)

type Producer struct {
	rdb *redis.Client
}

func NewProducer(rdb *redis.Client) *Producer {
	return &Producer{
		rdb: rdb,
	}
}

func (p *Producer) Enqueue(
	ctx context.Context,
	queue string,
	job Job,
) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}

	return p.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: queue,
		Values: map[string]interface{}{
			"payload": string(data),
		},
	}).Err()
}
