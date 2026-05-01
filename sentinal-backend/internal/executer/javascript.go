package executor

import (
	"os"
	"path/filepath"

	"sentinal-backend/internal/models"
)

type JSExecutor struct{}

func (j JSExecutor) Execute(job models.Job) (Result, error) {
	tmpDir := os.TempDir()
	filePath := filepath.Join(tmpDir, job.ID+".js")

	err := os.WriteFile(filePath, []byte(job.Code), 0644)
	if err != nil {
		return Result{}, err
	}
	defer os.Remove(filePath)

	stdout, stderr, err := runInDocker("node:20-alpine", filePath, "/app/code.js", "node", "/app/code.js")

	return Result{
		Stdout: stdout,
		Stderr: stderr,
	}, err
}
