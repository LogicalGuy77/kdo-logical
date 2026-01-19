//go:build mage

package main

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"time"
)

type IsolatedExecutor struct {
	timeout time.Duration
}

func NewIsolatedExecutor() *IsolatedExecutor {
	return &IsolatedExecutor{
		timeout: 30 * time.Minute,
	}
}

func (e *IsolatedExecutor) ExecuteMageTarget(ctx context.Context, target string, args ...string) (string, error) {
	execCtx, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()

	cmdArgs := append([]string{target}, args...)
	cmd := exec.CommandContext(execCtx, "mage", cmdArgs...)

	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output

	err := cmd.Run()
	outputStr := output.String()

	if err != nil {
		if execCtx.Err() == context.DeadlineExceeded {
			return outputStr, fmt.Errorf("execution timeout after %v", e.timeout)
		}
		return outputStr, fmt.Errorf("mage target failed: %w", err)
	}

	return outputStr, nil
}
