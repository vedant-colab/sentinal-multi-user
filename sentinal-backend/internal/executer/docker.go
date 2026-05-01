package executor

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"time"
)

func runInDocker(image, filePath, containerPath string, args ...string) (string, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	filePath = filepath.ToSlash(filePath)
	cmdArgs := append([]string{
		"run", "--rm",
		"--network=none",
		"--memory=100m",
		"--cpus=0.5",
		"-v", filePath + ":" + containerPath,
		image,
	}, args...)

	cmd := exec.CommandContext(ctx, "docker", cmdArgs...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	if ctx.Err() == context.DeadlineExceeded {
		return "", "execution timed out", ctx.Err()
	}
	return stdout.String(), stderr.String(), err
}
