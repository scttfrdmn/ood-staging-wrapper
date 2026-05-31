package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// manifest records what a submit staged, so a later status invocation (a
// separate process) knows the S3 output URI and the local results destination
// to sync back. Stored under the staging state dir keyed by the inner job ID.
type manifest struct {
	JobID      string            `json:"job_id"`
	OutputURI  string            `json:"output_uri,omitempty"`
	Downloads  map[string]string `json:"downloads,omitempty"` // s3 output URI -> local dir
	Bucket     string            `json:"bucket"`
	Prefix     string            `json:"prefix"`
	JobPrefix  string            `json:"job_prefix"` // s3://bucket/prefix/jobID
}

// stateDir is where manifests live. Override with OOD_STAGING_STATE_DIR (tests).
func stateDir() string {
	if d := os.Getenv("OOD_STAGING_STATE_DIR"); d != "" {
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), "ood-staging")
	}
	return filepath.Join(home, ".local", "share", "ood-staging")
}

func manifestPath(jobID string) string {
	return filepath.Join(stateDir(), jobID+".json")
}

func saveManifest(m manifest) error {
	if err := os.MkdirAll(stateDir(), 0o700); err != nil {
		return fmt.Errorf("create staging state dir: %w", err)
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(manifestPath(m.JobID), b, 0o600)
}

func loadManifest(jobID string) (manifest, bool) {
	var m manifest
	b, err := os.ReadFile(manifestPath(jobID))
	if err != nil {
		return m, false
	}
	if json.Unmarshal(b, &m) != nil {
		return m, false
	}
	return m, true
}

func removeManifest(jobID string) {
	_ = os.Remove(manifestPath(jobID))
}
