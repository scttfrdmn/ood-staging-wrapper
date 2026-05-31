package staging

import (
	"context"
	"fmt"
	"os/exec"
)

// Syncer copies data between the local filesystem and S3. It is an interface so
// tests can substitute a recorder and the binary can pick s5cmd or aws at runtime.
type Syncer interface {
	// Up copies a local path (file or directory) to an s3:// URI.
	Up(ctx context.Context, localSrc, s3Dst string) error
	// Down copies an s3:// URI (prefix) to a local directory.
	Down(ctx context.Context, s3Src, localDst string) error
	// Remove deletes an s3:// prefix (used for cleanup).
	Remove(ctx context.Context, s3Prefix string) error
}

// CommandRunner executes an external command; swapped out in tests.
type CommandRunner func(ctx context.Context, name string, args ...string) error

func execRunner(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s %v: %w: %s", name, args, err, string(out))
	}
	return nil
}

// CLISyncer drives either s5cmd (fast, parallel) or the aws CLI (always present)
// via an injected CommandRunner.
type CLISyncer struct {
	Tool string // "s5cmd" or "aws"
	Run  CommandRunner
}

// NewCLISyncer returns a CLISyncer for the named tool, defaulting to s5cmd and
// falling back to the aws CLI for any other value. A nil runner uses os/exec.
func NewCLISyncer(tool string, run CommandRunner) *CLISyncer {
	if tool != "s5cmd" && tool != "aws" {
		tool = "s5cmd"
	}
	if run == nil {
		run = execRunner
	}
	return &CLISyncer{Tool: tool, Run: run}
}

func (c *CLISyncer) Up(ctx context.Context, localSrc, s3Dst string) error {
	if c.Tool == "s5cmd" {
		return c.Run(ctx, "s5cmd", "cp", localSrc, s3Dst)
	}
	return c.Run(ctx, "aws", "s3", "cp", "--recursive", localSrc, s3Dst)
}

func (c *CLISyncer) Down(ctx context.Context, s3Src, localDst string) error {
	if c.Tool == "s5cmd" {
		return c.Run(ctx, "s5cmd", "cp", s3Src+"/*", localDst)
	}
	return c.Run(ctx, "aws", "s3", "sync", s3Src, localDst)
}

func (c *CLISyncer) Remove(ctx context.Context, s3Prefix string) error {
	if c.Tool == "s5cmd" {
		return c.Run(ctx, "s5cmd", "rm", s3Prefix+"/*")
	}
	return c.Run(ctx, "aws", "s3", "rm", "--recursive", s3Prefix)
}
