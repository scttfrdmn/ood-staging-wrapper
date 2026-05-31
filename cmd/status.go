package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/scttfrdmn/ood-staging-wrapper/internal/ood"
	"github.com/scttfrdmn/ood-staging-wrapper/internal/staging"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status <job-id> -- <inner-adapter> status [inner-flags]",
	Short: "Run the inner adapter's status; sync outputs back to local on completion",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		inner, err := splitInner(cmd, args)
		if err != nil {
			return err
		}
		// The job ID is the first positional before the dash.
		dash := cmd.ArgsLenAtDash()
		if dash < 1 {
			return fmt.Errorf("status requires a <job-id> before '--'")
		}
		jobID := args[0]

		ctx := context.Background()
		out, err := runInner(ctx, inner, nil)
		if err != nil {
			return err
		}

		// Pass the inner status through verbatim, but act on a completed state.
		var js ood.JobStatus
		if json.Unmarshal(out, &js) == nil && js.Status == ood.StatusCompleted {
			if m, ok := loadManifest(jobID); ok && len(m.Downloads) > 0 {
				cfg := config()
				syncer := staging.NewCLISyncer(cfg.SyncTool, nil)
				for s3src, localDst := range m.Downloads {
					fmt.Fprintf(os.Stderr, "staging: syncing %s -> %s\n", s3src, localDst)
					if err := syncer.Down(ctx, s3src, localDst); err != nil {
						return fmt.Errorf("sync output %s: %w", s3src, err)
					}
				}
				if cfg.Cleanup && m.JobPrefix != "" {
					if err := syncer.Remove(ctx, m.JobPrefix); err != nil {
						fmt.Fprintf(os.Stderr, "warning: staging cleanup of %s failed: %v\n", m.JobPrefix, err)
					}
				}
				removeManifest(jobID)
			}
		}

		// Emit the inner adapter's status output unchanged.
		fmt.Print(string(out))
		if !strings.HasSuffix(string(out), "\n") {
			fmt.Println()
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
