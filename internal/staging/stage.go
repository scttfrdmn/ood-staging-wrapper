// Package staging implements transparent data staging between a cluster
// filesystem and S3 around an inner OOD compute adapter. Researchers describe
// jobs in terms of local paths; the wrapper uploads inputs to S3, rewrites the
// job spec to reference the S3 URIs, runs the inner adapter, and on completion
// syncs outputs back to a local results directory.
package staging

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

// Config controls a staging run.
type Config struct {
	Bucket   string // staging bucket (no scheme)
	Prefix   string // key prefix under the bucket, e.g. "ood-staging"
	SyncTool string // "s5cmd" (default) or "aws"
	Cleanup  bool   // remove the staging prefix after a completed sync
}

// InputURI returns the s3:// URI for a job's staged input prefix.
func (c Config) InputURI(jobID string) string {
	return c.uri(jobID, "input")
}

// OutputURI returns the s3:// URI for a job's staged output prefix.
func (c Config) OutputURI(jobID string) string {
	return c.uri(jobID, "output")
}

func (c Config) uri(jobID, kind string) string {
	p := strings.Trim(c.Prefix, "/")
	parts := []string{c.Bucket}
	if p != "" {
		parts = append(parts, p)
	}
	parts = append(parts, jobID, kind)
	return "s3://" + strings.Join(parts, "/")
}

// IsLocalPath reports whether v is a local filesystem path (not already an S3
// URI, an http(s) URL, or empty). Used to decide which job-spec fields to stage.
func IsLocalPath(v string) bool {
	if v == "" {
		return false
	}
	if strings.Contains(v, "://") {
		return false // s3://, http://, https://, file:// — already a URI
	}
	return true
}

// stageableFields are the job-spec keys whose local-path values are uploaded to
// S3 before submission. Output fields are handled separately (synced back).
var inputFields = []string{"input", "input_path", "input_dir", "data", "data_path"}

// outputFields name where the inner adapter writes results; they are rewritten
// to the staged S3 output URI on submit and synced back to the local value on
// completion.
var outputFields = []string{"output", "output_path", "output_dir", "results", "results_path"}

// Plan is the set of upload/rewrite/download actions derived from a job spec.
type Plan struct {
	// Uploads maps a local source path to its destination S3 URI.
	Uploads map[string]string
	// Downloads maps an S3 output URI to the local destination to sync on
	// completion.
	Downloads map[string]string
	// Spec is the rewritten job spec (local paths replaced with S3 URIs).
	Spec map[string]any
}

// BuildPlan inspects a decoded job spec and produces the staging plan: which
// local input paths to upload, which S3 output URI to substitute, and where to
// sync results back. It mutates a copy of the spec, leaving the input untouched.
func BuildPlan(cfg Config, jobID string, spec map[string]any) Plan {
	plan := Plan{
		Uploads:   map[string]string{},
		Downloads: map[string]string{},
		Spec:      map[string]any{},
	}
	for k, v := range spec {
		plan.Spec[k] = v
	}

	for _, f := range inputFields {
		if s, ok := plan.Spec[f].(string); ok && IsLocalPath(s) {
			dst := cfg.InputURI(jobID) + "/" + filepath.Base(strings.TrimRight(s, "/"))
			plan.Uploads[s] = dst
			plan.Spec[f] = dst
		}
	}

	for _, f := range outputFields {
		if s, ok := plan.Spec[f].(string); ok && IsLocalPath(s) {
			out := cfg.OutputURI(jobID)
			plan.Downloads[out] = s
			plan.Spec[f] = out
		}
	}

	return plan
}

// EncodeSpec serializes a rewritten job spec back to JSON for the inner adapter.
func EncodeSpec(spec map[string]any) ([]byte, error) {
	b, err := json.Marshal(spec)
	if err != nil {
		return nil, fmt.Errorf("encode rewritten spec: %w", err)
	}
	return b, nil
}
