package pubsub

import (
	"context"
	"ekhoes-server/cache"
)

func Publish(message string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	return cache.RedisGetConnection().Publish(ctx, "my-channel", message).Err()
}
