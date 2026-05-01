package queue

import (
	"context"
	"time"
)

func (r *RedisClient) PopJob(ctx context.Context) (string, error) {
	result, err := r.Client.BLPop(ctx, 5*time.Second, RetryQueue, JobQueue).Result()
	if err != nil {
		return "", err
	}

	return result[1], nil
}
