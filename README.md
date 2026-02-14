# Ethereum Watcher

Ethereum Watcher is a Go service that tracks validator duty performance by epoch and exports operational metrics for Prometheus.
It uses both Beacon Node API and beaconcha.in API as data sources to provide an external and independent monitoring view.

## Table of Contents

- [Purpose](#purpose)
- [Requirements](#requirements)
- [Quick Start](#quick-start)
- [Configuration Example (`cmd/config.example.yaml`)](#configuration-example-cmdconfigexampleyaml)
- [Key Source Model](#key-source-model)
- [Environment Variables (`cmd/.env`)](#environment-variables-cmdenv)
- [Endpoints](#endpoints)
- [Package Layout](#package-layout)
- [Runtime Flow](#runtime-flow)
  - [Startup](#startup)
  - [Watch Loop](#watch-loop)
- [Epoch Window Model](#epoch-window-model)
- [Error Handling and Retry Strategy](#error-handling-and-retry-strategy)
- [Graceful Shutdown](#graceful-shutdown)
- [Metrics Overview](#metrics-overview)

## Purpose

`ethereum-watcher` continuously:

1. Collects validator keys from GitHub repositories.
2. Pulls chain data from Beacon Node API and beaconcha.in API.
3. Calculates validator duty performance per epoch.
4. Exposes Prometheus metrics for monitoring and alerting.

This project is designed as a validator performance meter for a redundant monitoring system, based on external validator data rather than internal Ethereum client metrics.

In addition to baseline duty metrics, the service tracks effectiveness scores inspired by RAVER v3.0:

- `proposer_effectiveness`
- `attester_effectiveness`
- `validator_effectiveness`

These follow the approach described by Rated Network in the RAVER v3.0 methodology:
[RAVER v3.0 Methodology](https://docs.rated.network/documentation/methodologies/ethereum/rated-effectiveness-rating/raver-v3.0-current)

## Requirements

- Go 1.22+
- Beacon Node endpoint
- Beaconchain endpoint
- GitHub access token (for validator key repositories)

## Quick Start

1. Prepare a config file at `cmd/config.yaml`.
2. Prepare an environment file at `cmd/.env`.
3. Run the service:

```bash
CONFIG_PATH=./cmd/config.yaml ENV_PATH=./cmd/.env go run ./cmd
```

Or:

```bash
make run
```

## Configuration Example (`cmd/config.example.yaml`)

```yaml
listenOn: "8081"
network: mainnet
beaconnodeEndpoint: http://127.0.0.1:5052
beaconchainEndpoint: https://beaconcha.in
keys:
  cluster:
    owner: sj
    repo: ethereum-charts
    paths:
      - values/lido-mainnet
  keystore:
    owner: sj
    repo: ethereum-watcher-keystore
    paths:
      - mainnet
```

Both `keys.cluster` and `keys.keystore` support either `path` (single path) or `paths` (multiple paths).

## Key Source Model

This project is connected to a Helm-chart based ethereum validator deployment workflow.

- `keys.cluster` is designed to read validator key definitions from chart repositories.
- The watcher scans the configured GitHub paths, loads `validator-*.yaml` files, and extracts validator public keys by node bucket.

`keys.keystore` is the extension point for external key sources that are managed outside Helm chart configs.

- Keystore files can provide simple node-to-pubkey mappings.
- Keys from `keys.cluster` and `keys.keystore` are merged before validator status checks.
- This lets you add external validator groups without changing core watcher logic.

## Environment Variables (`cmd/.env`)

```env
BEACONCHAIN_API_KEY=
GITHUB_ACCESS_TOKEN=
```

Environment overrides:

- `CONFIG_PATH` (default: `config.yaml`)
- `ENV_PATH` (default: `.env`)
- `BEACONCHAIN_API_KEY`
- `GITHUB_ACCESS_TOKEN`

## Endpoints

- Health check: `GET /healthz`
- Metrics: `GET /metrics`

## Package Layout

- `cmd`
  - Application entrypoint.
  - Dependency wiring, signal handling, and process lifecycle orchestration.
- `core`
  - Configuration loading and validation (`LoadConfig`, `Validate`).
  - HTTP server for `/healthz` and `/metrics`, including graceful shutdown.
- `httpclient`
  - Shared HTTP GET/POST layer with status validation and API key handling.
- `internal/apijson`
  - Shared decoder for API responses in the `{"data": ...}` format.
- `beaconchainclient`, `beaconnodeclient`
  - API adapters for Beaconchain and Beacon Node endpoints.
- `githubclient`
  - Validator key retrieval and parsing from GitHub repositories.
- `key`
  - Validator key indexing and status summarization.
  - Worker-pool based validator status fetch with retries.
- `slot`
  - Slot, committee, and attestation data retrieval.
- `committee`
  - Sync committee membership and reward retrieval.
- `chainwatcher`
  - Epoch window cache management and epoch transition updates.
- `watcher`
  - Top-level orchestration for per-epoch duty processing and metric updates.

## Runtime Flow

### Startup

1. Load and validate configuration in `cmd/main.go`.
2. Create the root context with signal handling (`SIGINT`, `SIGTERM`).
3. Start the metrics HTTP server via `core.ListenAndServe`.
4. Build all clients and services.
5. Start the watcher loop with `watcher.Watch(ctx)`.

### Watch Loop

Each watcher cycle follows this order:

1. Initialize (`initialize`)
   - Set watch epoch to `justified_epoch - 2` with `chainwatcher.Init`.
   - Load validator keys via `FetchValidators`.
2. Execute cycle (`executeWatchCycle`)
   - Refresh validator keys if the update window has elapsed.
   - Evaluate proposals, attestations, and sync committee participation.
   - Update metrics and print per-epoch summary output.
3. Wait for epoch change (`waitUntilEpochChanges`)
   - Poll justified epoch from beacon node.
   - On change, call `chainwatcher.UpdateChain`.
4. Exit cleanly when context is canceled.

## Epoch Window Model

`chainwatcher` keeps a rolling 4-epoch window:

1. `OldestEpochIndex`
2. `PrevEpochIndex`
3. `WatchEpochIndex`
4. `NextEpochIndex`

When an epoch advances, the window is shifted and only the new `Next` epoch data is fetched.

## Error Handling and Retry Strategy

- `httpclient`
  - Wraps HTTP status failures as typed errors.
  - Treats `404` as expected in some missed/orphaned slot cases.
- `key.Service`
  - Processes validator queries in batches using workers.
  - Aggregates batch-level failures and returns a summarized error.
  - Uses exponential backoff in `retryableRequest`.
- `chainwatcher`
  - Retries fetches for epochs, committees, slots, attestations, and sync rewards.
  - Uses context-aware sleeping so cancellation is immediate.
- `watcher`
  - Logs cycle failures and continues rather than terminating the process.
  - Retries cycle execution when missed-attestation rate is abnormally high.

## Graceful Shutdown

Shutdown behavior is coordinated through the root context:

1. A process signal cancels the root context.
2. `watcher.Watch(ctx)` exits its loop cleanly.
3. `core.ListenAndServe(ctx, ...)` gracefully shuts down the HTTP server.
4. Main exits after both components stop.

## Metrics Overview

Primary namespace: `ethereum_watcher_*`

- Key status
  - `ethereum_watcher_key_status`
- Proposal and attestation counters
  - `ethereum_watcher_missed_attestations_total`
  - `ethereum_watcher_missed_block_total`
  - `ethereum_watcher_proposed_block_total`
- Success rates and inclusion delay
  - Head/source/target vote success rates
  - Sync participation rate
  - Inclusion delay min/max/avg
- Effectiveness indicators (RAVER-style)
  - `proposer_effectiveness`
  - `attester_effectiveness`
  - `validator_effectiveness`
