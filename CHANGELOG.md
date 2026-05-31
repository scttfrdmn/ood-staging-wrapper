# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-05-30

### Added
- Initial release — a transparent S3 staging wrapper around any inner OOD compute
  adapter (aws-openondemand#7). Makes S3-native adapters (SageMaker Training, EMR
  Serverless, HealthOmics) usable by researchers who work in local filesystem paths.
- `submit`: detects local input paths in the JSON job spec, uploads them to
  `s3://<bucket>/<prefix>/<job>/input/`, rewrites the spec to the S3 URIs, and execs the
  inner adapter's `submit`. Records a manifest so a later `status` can sync results back.
- `status`: runs the inner adapter's `status`; on a `completed` state, syncs
  `s3://<bucket>/<prefix>/<job>/output/` back to the local results directory and cleans up
  the staging prefix (`--cleanup`, default on). The inner status output is passed through
  unchanged.
- `delete` / `info`: pass through to the inner adapter (delete also drops local staging state).
- Pluggable transfer tool: `--sync-tool s5cmd` (default, parallel) or `aws` (S3 CLI).
- Flags: `--staging-bucket` (required), `--staging-prefix` (default `ood-staging`),
  `--sync-tool`, `--cleanup`.
- Table-driven unit tests for local-path detection, S3 URI construction, job-spec
  rewriting, and the s5cmd/aws sync command surface (no live AWS).
- CI + tag-triggered goreleaser release (cosign-signed multi-arch binaries).
