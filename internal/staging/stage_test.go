package staging

import (
	"context"
	"reflect"
	"testing"
)

func TestIsLocalPath(t *testing.T) {
	cases := map[string]bool{
		"/data/in.fastq":       true,
		"relative/path":        true,
		"s3://bucket/key":      false,
		"https://example/x":    false,
		"file:///tmp/x":        false,
		"":                     false,
	}
	for in, want := range cases {
		if got := IsLocalPath(in); got != want {
			t.Errorf("IsLocalPath(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestConfigURIs(t *testing.T) {
	cfg := Config{Bucket: "ood-staging", Prefix: "jobs"}
	if got, want := cfg.InputURI("j1"), "s3://ood-staging/jobs/j1/input"; got != want {
		t.Errorf("InputURI = %q, want %q", got, want)
	}
	if got, want := cfg.OutputURI("j1"), "s3://ood-staging/jobs/j1/output"; got != want {
		t.Errorf("OutputURI = %q, want %q", got, want)
	}
	// empty prefix must not produce a double slash
	bare := Config{Bucket: "b"}
	if got, want := bare.InputURI("j2"), "s3://b/j2/input"; got != want {
		t.Errorf("bare InputURI = %q, want %q", got, want)
	}
}

func TestBuildPlan(t *testing.T) {
	cfg := Config{Bucket: "stg", Prefix: "p"}
	spec := map[string]any{
		"job_name":   "run1",
		"input":      "/data/reads.fastq",
		"output":     "/home/me/results",
		"input_path": "s3://already/stored", // must be left untouched
		"num_cores":  4,
	}
	plan := BuildPlan(cfg, "job-7", spec)

	// input uploaded + rewritten
	wantUploads := map[string]string{
		"/data/reads.fastq": "s3://stg/p/job-7/input/reads.fastq",
	}
	if !reflect.DeepEqual(plan.Uploads, wantUploads) {
		t.Errorf("Uploads = %v, want %v", plan.Uploads, wantUploads)
	}
	if plan.Spec["input"] != "s3://stg/p/job-7/input/reads.fastq" {
		t.Errorf("input not rewritten: %v", plan.Spec["input"])
	}
	// output rewritten + download recorded
	wantDownloads := map[string]string{
		"s3://stg/p/job-7/output": "/home/me/results",
	}
	if !reflect.DeepEqual(plan.Downloads, wantDownloads) {
		t.Errorf("Downloads = %v, want %v", plan.Downloads, wantDownloads)
	}
	if plan.Spec["output"] != "s3://stg/p/job-7/output" {
		t.Errorf("output not rewritten: %v", plan.Spec["output"])
	}
	// already-S3 field untouched
	if plan.Spec["input_path"] != "s3://already/stored" {
		t.Errorf("input_path should be untouched, got %v", plan.Spec["input_path"])
	}
	// non-path field preserved
	if plan.Spec["num_cores"] != 4 {
		t.Errorf("num_cores mangled: %v", plan.Spec["num_cores"])
	}
	// original spec not mutated
	if spec["input"] != "/data/reads.fastq" {
		t.Errorf("BuildPlan mutated the input spec: %v", spec["input"])
	}
}

func TestBuildPlanNoLocalPaths(t *testing.T) {
	cfg := Config{Bucket: "stg"}
	spec := map[string]any{"job_name": "x", "input": "s3://b/in", "output": "s3://b/out"}
	plan := BuildPlan(cfg, "j", spec)
	if len(plan.Uploads) != 0 || len(plan.Downloads) != 0 {
		t.Errorf("expected no staging actions, got uploads=%v downloads=%v", plan.Uploads, plan.Downloads)
	}
}

// recordingRunner captures the commands a Syncer would execute.
type recordingRunner struct{ calls [][]string }

func (r *recordingRunner) run(_ context.Context, name string, args ...string) error {
	r.calls = append(r.calls, append([]string{name}, args...))
	return nil
}

func TestCLISyncerS5cmd(t *testing.T) {
	rr := &recordingRunner{}
	s := NewCLISyncer("s5cmd", rr.run)
	ctx := context.Background()
	_ = s.Up(ctx, "/data/x", "s3://b/in")
	_ = s.Down(ctx, "s3://b/out", "/home/results")
	_ = s.Remove(ctx, "s3://b/job")

	want := [][]string{
		{"s5cmd", "cp", "/data/x", "s3://b/in"},
		{"s5cmd", "cp", "s3://b/out/*", "/home/results"},
		{"s5cmd", "rm", "s3://b/job/*"},
	}
	if !reflect.DeepEqual(rr.calls, want) {
		t.Errorf("s5cmd calls = %v, want %v", rr.calls, want)
	}
}

func TestCLISyncerAWS(t *testing.T) {
	rr := &recordingRunner{}
	// explicitly selecting aws uses the S3 CLI surface
	s := NewCLISyncer("aws", rr.run)
	if s.Tool != "aws" {
		t.Fatalf("expected aws, got %q", s.Tool)
	}
	ctx := context.Background()
	_ = s.Up(ctx, "/data/x", "s3://b/in")
	_ = s.Down(ctx, "s3://b/out", "/home/results")

	want := [][]string{
		{"aws", "s3", "cp", "--recursive", "/data/x", "s3://b/in"},
		{"aws", "s3", "sync", "s3://b/out", "/home/results"},
	}
	if !reflect.DeepEqual(rr.calls, want) {
		t.Errorf("aws calls = %v, want %v", rr.calls, want)
	}
}

func TestCLISyncerUnknownDefaultsToS5cmd(t *testing.T) {
	// an unrecognized tool name falls back to the documented default, s5cmd
	if s := NewCLISyncer("rclone", nil); s.Tool != "s5cmd" {
		t.Fatalf("unknown tool should default to s5cmd, got %q", s.Tool)
	}
}
