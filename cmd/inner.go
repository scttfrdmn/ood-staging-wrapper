package cmd

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

// splitInner returns the inner adapter argv (everything after "--"). cobra
// places those tokens in args when ArgsLenAtDash >= 0.
func splitInner(cmd *cobra.Command, args []string) ([]string, error) {
	dash := cmd.ArgsLenAtDash()
	if dash < 0 || dash >= len(args) {
		return nil, fmt.Errorf("no inner adapter command given; expected '... -- <adapter> <subcommand>'")
	}
	return args[dash:], nil
}

// runInner executes the inner adapter argv, feeding stdin (may be nil) and
// returning its stdout. stderr is streamed through to the caller's stderr.
func runInner(ctx context.Context, argv []string, stdin []byte) ([]byte, error) {
	if len(argv) == 0 {
		return nil, fmt.Errorf("empty inner command")
	}
	c := exec.CommandContext(ctx, argv[0], argv[1:]...)
	if stdin != nil {
		c.Stdin = bytes.NewReader(stdin)
	}
	var out bytes.Buffer
	c.Stdout = &out
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		return out.Bytes(), fmt.Errorf("inner adapter %v: %w", argv, err)
	}
	return out.Bytes(), nil
}
