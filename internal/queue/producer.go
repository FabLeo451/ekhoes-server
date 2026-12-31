package queue

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

type Producer struct {
	redis *redis.Client
}

func NewProducer(rdb *redis.Client) *Producer {
	return &Producer{
		redis: rdb,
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

	return p.redis.XAdd(ctx, &redis.XAddArgs{
		Stream: queue,
		Values: map[string]interface{}{
			"payload": string(data),
		},
	}).Err()
}

func (p *Producer) GetJobs(ctx context.Context, stream string) ([]Job, error) {
	entries, err := p.redis.XRange(ctx, stream, "-", "+").Result()
	if err != nil {
		return nil, err
	}

	jobs := make([]Job, 0, len(entries))

	for _, entry := range entries {
		raw, ok := entry.Values["payload"].(string)
		if !ok {
			continue
		}

		var job Job

		if err := json.Unmarshal([]byte(raw), &job); err != nil {
			return nil, err
		}

		jobs = append(jobs, job)
	}

	return jobs, nil
}
