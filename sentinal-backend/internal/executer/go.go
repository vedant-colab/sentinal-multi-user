package executor

import (
	"os"
	"path/filepath"

	"sentinal-backend/internal/models"
)

type GoExecutor struct{}

func (g GoExecutor) Execute(job models.Job) (Result, error) {
	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, job.ID+".go")

	err := os.WriteFile(filePath, []byte(job.Code), 0644)
	if err != nil {
		return Result{}, err
	}
	defer os.Remove(filePath)

	stdout, stderr, err := runInDocker("golang:1.22-alpine", filePath, "/app/code.go", "go", "run", "/app/code.go")

	return Result{
		Stdout: stdout,
		Stderr: stderr,
	}, err
}
