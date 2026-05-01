package queue

import (
	"context"
	"encoding/json"
	"sentinal-backend/internal/models"
)

const JobQueue = "execution_jobs"
const RetryQueue = "execution_retry_jobs"
const DeadLetterQueue = "execution_dead_jobs"
const MaxRetries = 3

func (r *RedisClient) PushJob(ctx context.Context, job models.Job) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return r.Client.RPush(ctx, JobQueue, data).Err()
}

func (r *RedisClient) PushRetryJob(ctx context.Context, job models.Job) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return r.Client.RPush(ctx, RetryQueue, data).Err()
}

func (r *RedisClient) PushDeadJob(ctx context.Context, job models.Job) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return r.Client.RPush(ctx, DeadLetterQueue, data).Err()
}
