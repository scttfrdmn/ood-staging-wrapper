package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// delete and info are pure pass-throughs to the inner adapter — staging does not
// transform them. delete additionally drops any local staging manifest for the
// job so state does not leak.

var deleteCmd = &cobra.Command{
	Use:                "delete <job-id> -- <inner-adapter> delete [inner-flags]",
	Short:              "Pass through to the inner adapter's delete (and drop staging state)",
	Args:               cobra.MinimumNArgs(1),
	DisableFlagParsing: false,
	RunE: func(cmd *cobra.Command, args []string) error {
		inner, err := splitInner(cmd, args)
		if err != nil {
			return err
		}
		jobID := args[0]
		out, err := runInner(context.Background(), inner, nil)
		if len(out) > 0 {
			fmt.Print(string(out))
		}
		removeManifest(jobID)
		return err
	},
}

var infoCmd = &cobra.Command{
	Use:   "info <job-id> -- <inner-adapter> info [inner-flags]",
	Short: "Pass through to the inner adapter's info",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		inner, err := splitInner(cmd, args)
		if err != nil {
			return err
		}
		out, err := runInner(context.Background(), inner, nil)
		if len(out) > 0 {
			fmt.Fprint(os.Stdout, string(out))
		}
		return err
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(infoCmd)
}
