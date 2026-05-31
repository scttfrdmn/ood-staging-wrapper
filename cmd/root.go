// Package cmd implements the ood-staging-wrapper CLI: a transparent S3 staging
// layer that wraps an inner OOD compute adapter.
package cmd

import (
	"github.com/scttfrdmn/ood-staging-wrapper/internal/staging"
	"github.com/spf13/cobra"
)

var version = "dev" // overridden at release time via -ldflags -X .../cmd.version

var (
	stagingBucket string
	stagingPrefix string
	syncTool      string
	cleanup       bool
)

var rootCmd = &cobra.Command{
	Version: version,
	Use:     "ood-staging-wrapper [flags] -- <inner-adapter> <subcommand> [inner-flags]",
	Short:   "Stage local data to/from S3 around an inner OOD compute adapter",
	Long: `ood-staging-wrapper makes S3-native adapters (SageMaker Training, EMR
Serverless, HealthOmics) transparent to researchers who work in local paths.

On submit it uploads local input paths in the job spec to S3, rewrites the spec
to reference the S3 URIs, then execs the inner adapter. On a completed status it
syncs the staged S3 outputs back to the local results directory and cleans up.

Everything after '--' is the inner adapter command, run unchanged except for the
staged job spec piped to its stdin.`,
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func config() staging.Config {
	return staging.Config{
		Bucket:   stagingBucket,
		Prefix:   stagingPrefix,
		SyncTool: syncTool,
		Cleanup:  cleanup,
	}
}

func init() {
	pf := rootCmd.PersistentFlags()
	pf.StringVar(&stagingBucket, "staging-bucket", "", "S3 bucket for staged inputs/outputs (required)")
	pf.StringVar(&stagingPrefix, "staging-prefix", "ood-staging", "key prefix under the staging bucket")
	pf.StringVar(&syncTool, "sync-tool", "s5cmd", "data transfer tool: s5cmd (default) or aws")
	pf.BoolVar(&cleanup, "cleanup", true, "remove the staging prefix after a completed output sync")
}
