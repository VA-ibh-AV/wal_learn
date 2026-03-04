# keyvalue_wal

Quick benchmark documentation for the key/value store implementation.

## Benchmark command

```bash
go test -bench=. -benchmem
```

## Environment

- `pkg`: `github.com/VA-ibh-AV/keyvalue_wal`
- `goos`: `windows`
- `goarch`: `amd64`
- `cpu`: `Intel(R) Core(TM) i5-1035G1 CPU @ 1.00GHz`

## Phase 1: Normal key/value with storage benchmark

| Benchmark | Iterations | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|
| `BenchmarkKVSet-8` | 12 | 88331342 | 899 | 18 |
| `BenchmarkKVSetParallel-8` | 21 | 84848948 | 1504 | 13 |

## Phase 2: WAL

| Benchmark | Iterations | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|
| `BenchmarkKVSet-8` | 20 | 50164730 | 124 | 3 |
| `BenchmarkKVSetParallel-8` | 24 | 60219575 | 981 | 14 |

## Quick comparison

- `BenchmarkKVSet-8`: Phase 2 is faster and uses significantly less memory/allocations.
- `BenchmarkKVSetParallel-8`: Phase 2 is faster and uses less memory, but allocations are slightly higher.
