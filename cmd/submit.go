package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/scttfrdmn/ood-staging-wrapper/internal/staging"
	"github.com/spf13/cobra"
)

var submitCmd = &cobra.Command{
	Use:   "submit -- <inner-adapter> submit [inner-flags]",
	Short: "Stage local inputs to S3, then run the inner adapter's submit",
	RunE: func(cmd *cobra.Command, args []string) error {
		if stagingBucket == "" {
			return fmt.Errorf("--staging-bucket is required")
		}
		inner, err := splitInner(cmd, args)
		if err != nil {
			return err
		}

		raw, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("read job spec: %w", err)
		}
		var spec map[string]any
		if err := json.Unmarshal(raw, &spec); err != nil {
			return fmt.Errorf("decode job spec: %w", err)
		}

		cfg := config()
		// We need the job ID to key the S3 prefix, but the inner adapter assigns
		// it. Stage under a deterministic client-side ID derived from the job
		// name + content, then reconcile to the inner ID once known.
		stageID := provisionalID(spec)
		plan := staging.BuildPlan(cfg, stageID, spec)

		ctx := context.Background()
		syncer := staging.NewCLISyncer(cfg.SyncTool, nil)

		for src, dst := range plan.Uploads {
			fmt.Fprintf(os.Stderr, "staging: uploading %s -> %s\n", src, dst)
			if err := syncer.Up(ctx, src, dst); err != nil {
				return fmt.Errorf("stage input %s: %w", src, err)
			}
		}

		rewritten, err := staging.EncodeSpec(plan.Spec)
		if err != nil {
			return err
		}

		out, err := runInner(ctx, inner, rewritten)
		if err != nil {
			return err
		}
		jobID := strings.TrimSpace(string(out))

		// Record where to sync results back, keyed by the inner job ID.
		m := manifest{
			JobID:     jobID,
			OutputURI: cfg.OutputURI(stageID),
			Downloads: plan.Downloads,
			Bucket:    cfg.Bucket,
			Prefix:    cfg.Prefix,
			JobPrefix: strings.TrimSuffix(cfg.InputURI(stageID), "/input"),
		}
		if len(plan.Downloads) > 0 {
			if err := saveManifest(m); err != nil {
				fmt.Fprintf(os.Stderr, "warning: could not persist staging manifest for %s: %v\n", jobID, err)
			}
		}

		fmt.Println(jobID)
		return nil
	},
}

// provisionalID derives a stable staging prefix segment from the job spec when
// the inner adapter has not yet assigned an ID. Uses job_name when present.
func provisionalID(spec map[string]any) string {
	if n, ok := spec["job_name"].(string); ok && n != "" {
		return sanitize(n)
	}
	return "job"
}

func sanitize(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	return b.String()
}

func init() {
	rootCmd.AddCommand(submitCmd)
}
