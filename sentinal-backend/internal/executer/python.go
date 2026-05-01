package executor

import (
	"os"
	"path/filepath"
	"sentinal-backend/internal/models"
)

type PythonExecutor struct{}

func (p PythonExecutor) Execute(job models.Job) (Result, error) {
	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, job.ID+".py")

	err := os.WriteFile(filePath, []byte(job.Code), 0644)
	if err != nil {
		return Result{}, err
	}
	defer os.Remove(filePath)
	stdout, stderr, err := runInDocker("python:3.11-alpine", filePath, "/app/code.py", "python", "/app/code.py")
	return Result{
		Stdout: stdout,
		Stderr: stderr,
	}, err
}
