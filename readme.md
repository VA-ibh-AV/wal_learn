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

## Phase 1 vs Phase 2 comparison

- `BenchmarkKVSet-8`: Phase 2 is faster and uses significantly less memory/allocations.
- `BenchmarkKVSetParallel-8`: Phase 2 is faster and uses less memory, but allocations are slightly higher.

## Phase 3: Buffered I/O + binary encoding

In Phase 3, `kv_v2` uses:

- `bufio.Writer` for buffered WAL writes
- Binary record encoding (`key_len`, `value_len`, then bytes)

### Phase 3 benchmark results (`KV1` vs `KV2`)

| Benchmark | Iterations | ns/op | B/op | allocs/op |
|---|---:|---:|---:|---:|
| `BenchmarkKV1Writes-8` | 21 | 55896276 | 225 | 3 |
| `BenchmarkKV2Writes-8` | 6260266 | 172.6 | 24 | 4 |
| `BenchmarkKV1Reads-8` | 57382496 | 22.67 | 0 | 0 |
| `BenchmarkKV2Reads-8` | 56596948 | 21.79 | 0 | 0 |
| `BenchmarkKV1ParallelWrites-8` | 1 | 1305274600 | 6120 | 36 |
| `BenchmarkKV2ParallelWrites-8` | 4439578 | 260.5 | 24 | 4 |

### Phase 3 highlights

- Writes: `KV2` is dramatically faster than `KV1` (~323k times lower write latency).
- Parallel writes: `KV2` is dramatically faster than `KV1` (~5.0M times lower write latency).
- Reads: `KV2` is slightly faster than `KV1` (~4% lower read latency).
