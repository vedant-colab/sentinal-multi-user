package models

type Job struct {
	ID         string `json:"id"`
	Language   string `json:"language"`
	Code       string `json:"code"`
	Status     string `json:"status"`
	RetryCount int    `json:"retry_count"`
	RequestID  string `json:"request_id"`
}
