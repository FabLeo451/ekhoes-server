package queue

import (
	"context"
	"encoding/json"
	"time"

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

	job.Status = JobStatusWaiting
	job.MaxAttempts = 3
	job.CreatedAt = time.Now().UTC()
	job.UpdatedAt = time.Now().UTC()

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
