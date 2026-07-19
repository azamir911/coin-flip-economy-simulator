# Coin-Flip Economy Simulator

[![CI](https://github.com/azamir911/coin-flip-economy-simulator/actions/workflows/ci.yml/badge.svg)](https://github.com/azamir911/coin-flip-economy-simulator/actions/workflows/ci.yml)

A performance-oriented Go CLI for evaluating sequential coin-flip reward economies from streaming CSV data.

The simulator supports both reproducible Monte Carlo execution and closed-form analytical expectations, making it useful for comparing stochastic outcomes with their theoretical distribution.

## Highlights

- Sequential probability chains with configurable rewards per success depth
- Monte Carlo and analytical execution modes
- Streaming CSV input without loading the full player population into memory
- Deterministic simulation through explicit RNG seeds
- Parallel worker mode with stable per-player random streams
- Deterministic synthetic dataset generator for load and throughput testing
- Optional churn probability adjustment with safe clamping to `[0, 1]`
- Aggregated CSV output, property tests, race-tested concurrency, and benchmarks

## Quick start

Run a deterministic simulation using the synthetic examples:

```bash
go run ./cmd/simulator \
  --input examples/players.csv \
  --config examples/config.csv \
  --output output_results.csv \
  --threshold 1500 \
  --churn-multiplier 1.3 \
  --seed 12345
```

Run the closed-form analytical calculation:

```bash
go run ./cmd/simulator \
  --input examples/players.csv \
  --config examples/config.csv \
  --output analytical_results.csv \
  --threshold 1500 \
  --analytical
```

Build a binary:

```bash
go build -o simulator ./cmd/simulator
```

## Generate synthetic players

Create a reproducible dataset for load testing without committing large generated fixtures:

```bash
go run ./cmd/generate-players \
  --count 100000 \
  --seed 12345 \
  --churn-rate 0.05 \
  --output generated_players.csv
```

The generator writes rows incrementally, so the number of players is not constrained by application memory. Player identifiers use the `player_########` format and all generated values are synthetic.

| Flag | Default | Purpose |
|---|---:|---|
| `--count` | `10000` | Number of players to generate |
| `--seed` | `12345` | Deterministic generator seed |
| `--churn-rate` | `0.05` | Fraction of players marked as about to churn |
| `--output` | `generated_players.csv` | Generated CSV path |

Run the simulator against the generated population:

```bash
go run ./cmd/simulator \
  --input generated_players.csv \
  --config examples/config.csv \
  --output generated_results.csv \
  --seed 12345 \
  --workers 4
```

Root-level files matching `generated_*.csv` or `*_results.csv` are ignored by Git and should be treated as disposable generated data.

## Execution model

Each player receives:

```text
floor(rolls_sink / avg_multiplier)
```

interactions. During one interaction, flips are attempted sequentially. The first failure stops the interaction, while each successful depth adds its configured reward. The accumulated base reward is then multiplied by the player's `avg_multiplier`.

When `about_to_churn` is present and true, every success probability is multiplied by `--churn-multiplier` and clamped to the valid probability range.

### Monte Carlo mode

The default mode simulates every interaction using `math/rand/v2`.

- `--workers 1` uses one global random stream and is reproducible for a fixed seed.
- `--workers N` derives a stable PCG stream from the seed and CSV row index for each player.
- Parallel runs are reproducible for a fixed input, seed, and worker count, but their totals intentionally differ from the single-stream execution order.

### Analytical mode

`--analytical` computes the exact success-depth distribution for one interaction and aggregates expected values without sampling random paths.

Expected bucket contributions are rounded when written to integer count fields, so the result is an expectation summary rather than a synthetic simulation run.

## Input format

Player CSV columns:

| Column | Required | Description |
|---|---:|---|
| `user_id` | Yes | Stable player identifier |
| `rolls_sink` | Yes | Total available roll budget |
| `avg_multiplier` | Yes | Positive reward and interaction scaling factor |
| `about_to_churn` | No | Boolean-like value: `true`, `false`, `1`, `0`, or `yes` |

Configuration is a two-column CSV using `Input,Value` or `key,value` headers.

The canonical one-based keys are:

- `max_successes`
- `p_success_1` through `p_success_N`
- `points_success_1` through `points_success_N`

Probabilities may be decimals in `[0, 1]` or percentages such as `60%`. A legacy zero-based format remains supported for compatibility.

The repository keeps `input_table.csv` and `config_table.csv` as the original full-size test fixtures. Files under `examples/` are small synthetic demonstration fixtures, and `generate-players` can create arbitrary synthetic populations for load testing.

## Simulator CLI flags

| Flag | Default | Purpose |
|---|---|---|
| `--input` | `examples/players.csv` | Player CSV path |
| `--config` | `examples/config.csv` | Configuration CSV path |
| `--output` | `output_results.csv` | Aggregated output path |
| `--threshold` | `0` | Strict player-total threshold for `players_above_threshold` |
| `--churn-multiplier` | `1.3` | Probability multiplier for players marked as about to churn |
| `--seed` | random | Deterministic RNG seed |
| `--workers` | `1` | Number of simulation workers |
| `--analytical` | `false` | Use closed-form expectations instead of random simulation |

## Project structure

```text
cmd/generate-players      Synthetic population generator
cmd/simulator             Simulator CLI entry point
internal/aggregation      Counters, merges, and threshold calculations
internal/config           Configuration parsing and validation
internal/domain           Domain types and invariants
internal/input            Streaming player CSV reader
internal/output           Aggregated CSV writer
internal/run              Pipeline orchestration and worker coordination
internal/simulation       Monte Carlo engine and analytical distribution
examples                  Small synthetic input and configuration files
```

## Quality checks

```bash
go test ./...
go test -race ./...
go test -bench=. -benchmem ./internal/simulation
```

The interaction hot path reuses scratch storage and is covered by deterministic tests, analytical property tests, concurrency validation, generator tests, full-size fixture smoke tests, and end-to-end CLI tests.
