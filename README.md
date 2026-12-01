# Listing Search Service

MLS listing search for a take-home interview: Go API + React UI over a small in-memory JSON dataset.

Not a production platform. Priorities are correctness, clear trade-offs, and easy live extension.

## Run

Requires **Go 1.22+** (benchmarks recorded with **go1.26.0**) and **Node.js 24.x** (tested on Node v24.22.1).

```bash
make setup

# Dev (built API binary + Vite; Ctrl+C stops both)
make dev
# UI http://localhost:5173  · API http://127.0.0.1:8000

# Production-like (one process)
make serve
# http://127.0.0.1:8000
```

**Ranking modes**

- Default API (`go run` without flags): `as-of` = current UTC date (live ranking).
- `make serve`, `make dev`, and Playwright: fixed `--as-of 2026-09-05` for reproducible demos against the sample dates.

## Verify

```bash
make test      # go test -race -cover + Vitest
make lint
make build
make e2e       # Playwright vs real Go + vite preview
make bench
make fuzz
```

## Architecture

```
HTTP parse → ValidateParams → filter → score → sort → paginate → JSON
```

- `internal/listing` — domain (load, validate, search)
- `internal/api` — HTTP wire parsing only; semantic validation is domain-owned
- `cmd/server` — timeouts, graceful shutdown, optional static files
- Frontend — draft vs applied filters; Vite proxies `/api` in dev

Ranking uses `ranked{index,score}` into the immutable slice and materializes `Result`s only for the requested page.

**Identity:** `(source, id)`. Same address from two MLS feeds = two listings. No cross-source dedupe.

## API

`GET /health` · `GET /api/listings/search`

| Param | Notes |
|-------|--------|
| `targetBudget` | Required desired price for ranking (finite > 0), **not** a hard max |
| `minPrice` / `maxPrice` | Optional inclusive finite ≥ 0; min ≤ max |
| `minBedrooms` | Optional integer ≥ 0 |
| `city` | Optional exact match (case-insensitive, trimmed) |
| `keyword` | Optional substring of `description` |
| `page` / `pageSize` | Defaults 1 / 10; pageSize integer 1–100 |

Malformed RawQuery (bad `%` escapes, `;` separators), unknown keys, duplicates, empty numerics → **400** `{detail, field?}`.  
Out-of-range page → **200**, `results: []`, accurate totals.

## Ranking

```
score = 0.7 * max(0, 1 - |price - budget| / budget)
      + 0.3 * 0.5^(ageDays / 14)
```

Sort full-precision; JSON score rounded to 4 decimals. Ties: listedDate DESC → source ASC → id ASC. Future `listedDate` vs `as-of` uses age 0.

## Complexity

N = listings, M = matches, P = page size (text lengths bounded).

- Filter O(N) · Score O(M) · Sort O(M log M) · Page build O(P)
- Auxiliary allocation O(N + P): rank slice is preallocated to `len(listings)`, then P result structs for the page

## Benchmarks

Machine: Apple M4, darwin/arm64. Go toolchain: **go1.26.0**.  
Command: `go test -bench=Search -benchmem -count=5 ./internal/listing`.  
Values below are representative samples from that suite. **B/op** is allocated bytes per operation from the Go harness — not peak RSS.

| Case | Before B/op | After B/op | Before allocs | After allocs | After ns/op |
|------|------------:|-----------:|--------------:|-------------:|------------:|
| 12 broad | 9,456 | 2,880 | 6 | 2 | ~1.3µs |
| 1k broad | 698,224 | 21,248 | 13 | 2 | ~101µs |
| 10k broad | 10.6M | 168,704 | 21 | 2 | ~1.6ms |
| 100k broad | 121M | ~1.6M | 31 | 2 | ~22ms |
| 100k selective | 30.8M | ~3.1M | 30,025 | 30,002 | ~9.5ms |

Re-run: `make bench`. No indexing/caching.

## Edge decisions

- Empty `results` is always `[]`, never null
- Pending/sold included (no status filter today)
- Static mode uses `FileServer` only (missing asset → 404)

## Limits & scaling

No auth, persistence, or typo-tolerant search. If N grows: keep the HTTP contract, introduce a store behind `Search`, push selective filters down, add dedupe only with an explicit product rule.
