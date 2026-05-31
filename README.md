# ood-staging-wrapper

[![CI](https://github.com/scttfrdmn/ood-staging-wrapper/actions/workflows/ci.yml/badge.svg)](https://github.com/scttfrdmn/ood-staging-wrapper/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/scttfrdmn/ood-staging-wrapper)](https://goreportcard.com/report/github.com/scttfrdmn/ood-staging-wrapper)
[![codecov](https://codecov.io/gh/scttfrdmn/ood-staging-wrapper/branch/main/graph/badge.svg)](https://codecov.io/gh/scttfrdmn/ood-staging-wrapper)
[![Go Reference](https://pkg.go.dev/badge/github.com/scttfrdmn/ood-staging-wrapper.svg)](https://pkg.go.dev/github.com/scttfrdmn/ood-staging-wrapper)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

A transparent S3 data-staging layer that wraps any inner [Open OnDemand](https://openondemand.org/)
compute adapter in the [aws-openondemand](https://github.com/scttfrdmn/aws-openondemand)
ecosystem. It makes S3-native backends (SageMaker Training, EMR Serverless, HealthOmics)
usable by researchers who think in terms of local filesystem paths (EFS/Lustre/NFS).

This is **optional and decoupled** — neither this tool nor the adapters depend on the other.
It's a composition pattern: prefix an adapter's invocation with the wrapper.

## How it works

```
submit:
  1. Read the JSON job spec from stdin
  2. Detect local input paths → upload to s3://<bucket>/<prefix>/<job>/input/
  3. Rewrite the spec so those fields point at the S3 URIs
  4. Exec the inner adapter's `submit` with the rewritten spec on stdin
  5. Record a manifest (S3 output URI → local results dir) and print the job ID

status:
  1. Exec the inner adapter's `status`
  2. If status == completed: sync s3://.../<job>/output/ → the local results dir,
     then clean up the staging prefix
  3. Pass the inner adapter's status output through unchanged
```

`delete` and `info` are pass-throughs to the inner adapter.

## Usage

```bash
# Wrap an adapter's submit — everything after `--` is the inner command.
ood-staging-wrapper submit \
  --staging-bucket my-ood-staging \
  -- /usr/local/lib/ood-adapters/ood-sagemaker-training-adapter submit --region us-west-2 < job.json

# Later, check status (syncs results back on completion):
ood-staging-wrapper status <job-id> \
  --staging-bucket my-ood-staging \
  -- /usr/local/lib/ood-adapters/ood-sagemaker-training-adapter status <job-id> --region us-west-2
```

Staged job-spec fields: inputs (`input`, `input_path`, `input_dir`, `data`, `data_path`)
are uploaded; outputs (`output`, `output_path`, `output_dir`, `results`, `results_path`)
are rewritten to S3 and synced back on completion. Fields already holding an `s3://`/URL
value are left untouched.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--staging-bucket` | *(required)* | S3 bucket for staged inputs/outputs |
| `--staging-prefix` | `ood-staging` | key prefix under the bucket |
| `--sync-tool` | `s5cmd` | transfer tool: `s5cmd` (parallel) or `aws` (S3 CLI) |
| `--cleanup` | `true` | remove the staging prefix after a completed output sync |

## Required IAM

The OOD instance role (or the role the adapter runs under) needs, on the staging bucket:
`s3:PutObject`, `s3:GetObject`, `s3:ListBucket`, and `s3:DeleteObject` (for `--cleanup`).
See the [aws-openondemand adapter guide](https://github.com/scttfrdmn/aws-openondemand/blob/main/docs/adapter-guide.md)
for the `clusters.d` wiring.

## License

MIT — see [LICENSE](LICENSE).
