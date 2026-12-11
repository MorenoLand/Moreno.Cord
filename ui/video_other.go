//go:build !windows

package ui

import (
	"context"
	"os/exec"
)

func hidden(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, args...)
}
