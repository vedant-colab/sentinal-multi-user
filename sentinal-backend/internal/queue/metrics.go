package queue

import "context"

func (r *RedisClient) QueueLength(ctx context.Context) (int64, error) {
	return r.Client.LLen(ctx, JobQueue).Result()
}
