package repository

import (
	"database/sql"
	"time"
)

type ExecutionRepository struct {
	DB *sql.DB
}

func NewExecutionRepository(db *sql.DB) *ExecutionRepository {
	return &ExecutionRepository{DB: db}
}

func (r *ExecutionRepository) CreateExecution(id, language, code string) error {
	_, err := r.DB.Exec(`
		INSERT INTO executions (id, language, code, status)
		VALUES ($1, $2, $3, 'pending')
	`, id, language, code)

	return err
}

func (r *ExecutionRepository) UpdateExecution(id, status, output, errMsg string) error {
	_, err := r.DB.Exec(`
		UPDATE executions
		SET status = $2,
		    output = $3,
		    error = $4,
		    completed_at = $5
		WHERE id = $1
	`, id, status, output, errMsg, time.Now())

	return err
}
