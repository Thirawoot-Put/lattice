# Approved Local V1 pilot release gate — owner decision, 2026-12-13

The owner approved a **validated workload boundary** for the pinned three-repository `dlp` project in `sit2`, using accepted binding `bind-8d47cfb0c6d8e8a2`. It is not an Engine repository-count cap. Full-platform and production readiness, real regulatory correctness and agent token/cost or elapsed-time superiority are not implied. Gate F formal approval and publication remain separate.

| Measure | Runs | Nearest-rank p95 threshold |
| --- | ---: | ---: |
| Fresh ingestion into separate derived states | 5 | ≤ 15,000 ms |
| Unchanged incremental ingestion | 20 | ≤ 1,000 ms |
| Representative indexed search | 30 | ≤ 250 ms |

All runs require zero functional failures. Each unchanged run must reuse all three repository snapshots; each verified candidate view must retain eight accepted HTTP operation, service and endpoint resolutions. The same manifest, accepted mapping, pinned source revisions, clean binary and environment apply throughout. The five cold runs use distinct project copies without `.state` or local config. Nearest-rank p95 is sorted sample at `ceil(0.95 × n)`; **for five cold samples it is the maximum observed value**, not a statistically robust population percentile estimate. Preserve every raw sample and failure.

An unchanged ingestion may activate a new knowledge-view ID while reusing all three source snapshots. The benchmark checks current freshness, pinned revisions and 8/8 accepted binding resolution on each resulting view; view-ID equality is not an acceptance requirement. An initial benchmark attempt stopped after one cold run because its harness incorrectly required view-ID equality. That attempt is preserved separately as a harness failure, not counted toward the approved 5/20/30 result.

The predeclared [search workload](pilot-search-workload.json) has 10 exact diagnostic, 10 exact HTTP endpoint and 10 configuration-reference searches, distributed over the five candidate views. Correctness checks include expected result counts, diagnostic/endpoint observation IDs and entity types, plus no truncation. The workload is pinned to the owner-supplied three source revisions. `scripts/benchmark_release.py` records process wall time, per-process CPU time and peak resident memory, SQLite/WAL sizes, host OS/CPU/RAM when available, binary SHA, version/analyzer/schema identity, mapping and manifest hashes, source pins, raw samples, nearest-rank p95 and pass/fail. RAM, CPU and database sizes are informational, with no extra thresholds.

These numerical criteria were approved for Local V1 pilot release validation and **passed on clean committed candidate b5e6aca**: cold p95 6,274.704 ms, incremental p95 382.244 ms and search p95 119.339 ms, with zero functional failures, 3/3 reuse and 8/8 accepted binding coverage. The owner formally accepted Gate F on 2026-12-14. Final `v1.0.0` package checks remain required before the local tag. The accepted permanent DLP state is never a benchmark destination.
