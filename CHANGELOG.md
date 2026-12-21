# Change Log

kid's public API is frozen and the 80-bit ID layout is fixed.

## v2.1.5 (2026-12-21)

### Changed

- `cmd/kid`: `-c` always generates and never reads stdin, so `kid -c N` no
  longer blocks on a held-open stdin. `echo <id> | kid -c 2` now generates
  instead of erroring.
- `cmd/kid`: `-c` with ID arguments is a conflict for any count; `kid -c 1 <id>`
  previously decoded silently.
- `cmd/kid`: buffered output for generate and decode (with stdout flush error
  checking); `kid -c 1000000` ~10x faster.

### Fixed

- `Scan`: a typed-nil `[]byte` (SQL NULL from some drivers, passed through
  unchanged by `database/sql`) now yields the zero `ID` instead of
  `ErrInvalidID`.
- `NewWithTime`: range check uses time comparisons; `UnixMilli` wraps past
  ±292 million years and such times were accepted with a bogus timestamp.

### Tests

- `TestIDDriverScanNilBytes`, `TestNewWithTimeOutOfRange` extremes: cover the
  fixes above.
- `FuzzUnmarshalJSON`: pre-filled receiver so the reset-to-zero checks can
  fail; independent accept predicate; assert the zero `ID` marshals to `null`.
- `TestSequence`: catch a decreasing timestamp; cover the 3906 sequence
  boundary.
- `TestParseInvalid`, `TestIDUnmarshalJSON_Error`: invalid-character inputs
  were the wrong length and were rejected for length; now 16 characters.
- `TestInvalid`: failure message prints the returned `ID`, not the expected one.
- `TestNewRandomVaries`, `TestNewWithTimeRandomVaries`: de-flake; full
  uniqueness across 20 draws failed ~0.018% of runs on a working RNG. Now
  require more than half distinct, which still fails a stuck RNG.
- `cmd/kid`: `-c` with a held-open stdin returns promptly; `-c 1 <id>`
  conflict; `kid -c N | kid` round trip.
- Test hardening: compile-time interface assertions (`interfaces_test.go`);
  `FuzzFromBytes` asserts a zero `ID` on error (matching `FuzzParse`/
  `FuzzUnmarshalJSON`); and `TestSequence`'s "not unique" message reports
  `lastSeq`, not `lastTS`.
- `resetClock`: zero `lastTime` so stubbed-clock tests start from a clean
  baseline; assert seed timestamp in `TestGetTSSequenceBorrow`.
- `TestIDDriverScanError`: pre-fill a non-zero sentinel `ID` and nil-guard
  errors so reset-to-zero on unsupported types is exercised.
- `cmd/kid`: add bare-`kid` `/dev/null` subtest in `TestGenerateOnDevNull`.

### Docs

- `go.mod`: fix a dangling cross-reference — `eval/bench`'s benchmarks are all
  `RunParallel`/`pb.Next`, and its `go.mod` never mentions `B.Loop`.
- `Scan`: the doc comment claimed the binary form can only be read through
  `Scan`; `FromBytes` and `UnmarshalBinary` also read it.
- `kid.go`: fix unresolved godoc links.
- `cmd/kid`: usage text describes when kid generates and that `-c` never reads
  stdin; comment notes unreadable stdin errors rather than generating.
- `kid.go`: document `rawLen (10)` on `FromBytes`, lowercase and
  reset-to-zero/`ErrInvalidID` on `UnmarshalJSON`, and link remaining bare
  `New` references.
- `go.mod`: note `encoding.TextAppender`/`BinaryAppender` alongside
  `testing.B.Loop` for the Go 1.24 floor.

## v2.1.4 (2026-12-13)

Tests and CI only; no library or CLI change.

### Fixed

- CI: test job ran root package only (`.`); now `./...`, so `cmd/kid` tests run.
- `cmd/kid` test: build the probe binary with a `.exe` suffix on Windows.

### Tests

- `TestEncodingMatchesStdlibBase32`: added (v2.1.3 referenced it uncommitted).
- `TestGetTSPreEpochClock`: pin the pre-1970 clamp.
- `cmd/kid`: `TestGenerateOnDevNull` covers the `/dev/null` stdin path.

### Docs

- `version()`: note pseudo-version and `+dirty`.
- `kid_test.go`: `// epoc` → `// epoch`.

## v2.1.3 (2026-12-06)

Minor bump to add tests to the kid CLI and put some edge-case protection in.

### Fixed

- `New`: edge-case protection, clamp a pre-1970 wall clock to the epoch in
  `getTS`. Only reachable when the system clock is set before 1970 (e.g. a dead
  RTC); such a reading made `UnixMilli` negative, wrapped through `uint64`,
  and poisoned `lastTime`, stranding generation on the increment path with
  out-of-range timestamps until the 64-bit counter wrapped (~4096 IDs later).
  `New` now stays monotonic and self-heals once the clock is corrected;
  `NewWithTime` already rejected such times.

- `cmd/kid`: generate from a non-interactive but empty stdin (an empty pipe,
  an empty redirected file, cron's `/dev/null`) instead of erroring under
  `-c N` or silently producing nothing. The generate-vs-inspect decision now
  depends on whether stdin carries data, not on whether it is a terminal;
  piped data with `-c` greater than 1 still errors.

### Tests

- `cmd/kid`: add a stdin-mode regression test (`main_test.go`).
- `TestEncodingMatchesStdlibBase32`: pin the text encoding against stdlib
  `encoding/base32` over kid's alphabet, across all 80 bit positions.
- `TestID_UnmarshalText`: the "too long" case now exercises a >16-char input.

### Docs

- `NewWithTime`: note that repeated calls with the same `t` share a sequence.
- `Timestamp`: a single corrected forward clock jump also runs it ahead.
- `FromBytes`: document the zero ID + `ErrInvalidID` result on a bad length.
- `Sequence`, `cmd/kid` usage and `version()`, and the `getTS` sentinel
  comment: wording corrections.

## v2.1.2 (2026-10-06)

### Changed

- `cmd/kid`: usage and errors to stderr; `-c N` rejected while inspecting.
- Removed the exported `ZeroID` var in favour of `Zero()` (commit fd59591);
  use `Zero()` for the nil-sentinel ID.

### Fixed

- `eval/uniqcheck`: reject `-count`/`-goroutines` < 1.

### Tests

- `TestGetTSClockRegression`: reset `lastTime` baseline.
- `FuzzUnmarshalJSON`: null round-trip.
- `TestIDTime`: table-driven, adversarial case.
- `TestEncodingNoDuplicates`.

### Docs

- doc updates for clarity

## v2.1.1 (2026-09-17)

### Fixed

- `getTS()` derived milli/seq via `time.Time.UnixNano()`, whose int64 range
  is documented as undefined past ~year 2262 — far short of the ID format's
  own ~10889 ceiling, and short of what `NewWithTime()` (which already used
  `UnixMilli()`+`Nanosecond()`) could reach. Switched `getTS()` to the same
  derivation `NewWithTime()` already used; `TestGetTSPastUnixNanoRange`
  confirms.
- `TestNewUniqueParallel` and `eval/uniqcheck` both detected duplicate ts+seq
  pairs by comparing the first 8 bytes of sorted IDs. Under v2's bit packing,
  that actually requires 4 bits of coincidental random agreement beyond a
  genuine collision to ever fire — stricter than what the check's own name and
  message claimed. Both now compare `Timestamp()`/`Sequence()` directly.
- `TestNewRandomVaries` accepted `≥2` distinct random values across 20 draws,
  which would still pass for a badly degraded RNG (e.g. stuck alternating
  between two values). Strengthened to require full uniqueness across the batch;
  verified negligible flake risk via the birthday bound and 20 repeated `-race`
  runs.

### Docs

- `ZeroID`'s null-handling policy stated in one place: JSON and SQL have
  a native null and ZeroID marshals to it; text and binary don't, so it
  encodes as its natural zero form. The `*ID`/JSON-null pointer behavior
  is now explicitly attributed to `encoding/json` itself, not to kid.
- `Scan`'s doc now states its reset-to-ZeroID behavior, matching every
  other `Unmarshal`-family method; `NewWithTime`'s doc no longer implies
  its sequence is derived "as in New," which overstated the similarity.

### Test

- Fixed a test comment claiming `l` is omitted from the encoding
  alphabet (it isn't — only `a, i, o, u` are).
- Removed a vacuous always-true guard in `TestIDMarshalJSON`.
- `TestNewWithTime` no longer re-derives its expected sequence with the
  implementation's own formula, which couldn't have caught a bug in that
  formula; replaced with an independently-computed value.
- `Scan`'s error-path test now covers `float64` alongside `int`.
- Fixed a stale `Scan("")` message on a test that actually calls
  `Scan(nil)`.
- `UnmarshalBinary` now tested with a too-long input, not just
  too-short; `AppendBinary` now tested with a `nil` prefix.
- `cmd/kid`: dropped a stray trailing space in the byte-dump format.

## v2.1.0

### Removed, a little late

- Removed `Encode(dst []byte) []byte`, a historical wart from rs/xid. It
  duplicated `AppendText`'s job but less safely: `AppendText` grows its buffer
  as needed, where `Encode` panicked on a `dst` shorter than 16 bytes with only
  a docstring to warn you. `AppendText` covers the same zero-allocation use case
  (pass a buffer with sufficient capacity) without the panic risk. Bundled into
  a minor release rather than a `/v3` bump as removing it was overlooked when I
  tagged `v2.0.0` hours ago.

### Fixed

- `cmd/kid`: decode errors now go to stderr instead of stdout, so
  `kid -c N | kid` output stays clean on the valid path.
- `TestIDDriverValue`: a vacuous `&&` should have been `||`;
  `ZeroID.Value()`'s nil/nil case was never actually being checked.
- `TestNewWithTime`: parenthesized the `%`/`>>` sequence calculation.
  Correct as written (Go gives the two operators equal precedence), but
  easy for a future edit to "fix" into the wrong grouping.

### Added

- Test coverage for `AppendText`, `MarshalBinary`, `AppendBinary`, and
  `UnmarshalBinary` — added for v2.0.0 but untested until now; coverage
  restored to 100%.

### Docs

- README trimmed to install/usage/CLI essentials.
- New DESIGN.md: byte layout, the v1→v2 bit-reclaim rationale, the full
  uniqueness/capacity discussion and verification recipes, and the
  package comparison table — all moved out of the README and the
  package doc.
- kid.go's package doc trimmed: dropped the inline usage example (real
  `Example` functions already cover it) and the Acknowledgments
  history, aiming for the density of Go's own uuid package doc.

## v2.0.0 - Modernizing and tidying up kid

Module path is now `github.com/mwyvr/kid/v2`; update imports accordingly.

### Breaking

- **ID layout**: the trailing 4 bytes (previously a clean 2-byte sequence
  / 2-byte random split) are now a single big-endian 32-bit field: a
  12-bit sequence in the high bits, followed by 20 bits of randomness in
  the low bits, with the sequence kept more significant so k-sortability
  is unaffected. v1's 2-byte sequence field only ever used its low 12
  bits — a constraint inherited from porting google/uuid's getV7Time(),
  where those 4 spare bits are forced by UUIDv7's version nibble, a
  constraint that never applied to kid's own layout. v2 reclaims them as
  randomness, raising the cross-process collision-avoidance figure from
  16 random bits (1 in 65,536) to 20 (1 in 1,048,576).

  IDs generated under v1 remain completely valid under v2 — they still
  decode, compare, sort, and round-trip correctly, since those operations
  treat the 10 bytes as opaque. Only `Sequence()`/`Random()` introspection
  is affected: calling either on a _pre-v2_ ID under v2 code will not
  recover the original v1 sequence/random split, since the bit boundaries
  moved. Identity, ordering, and storage are unaffected either way.
- `Sequence()` now returns `uint16` (was `int32`); `Random()` now returns
  `uint32` (was `int32`, and needed widening regardless since 20 bits no
  longer fits `uint16`).
- `FromString` renamed to `Parse`, aligning with `time.Parse`/`uuid.Parse`
  convention; no alias retained. `FuzzFromString` now `FuzzParse`.

### Added

- `MarshalBinary`/`UnmarshalBinary` (`encoding.BinaryMarshaler`/
  `BinaryUnmarshaler`), so `gob` and anything else that dispatches on
  that interface pair can use `ID` directly.
- `AppendText`/`AppendBinary` (`encoding.TextAppender`/`BinaryAppender`,
  new in Go 1.24): append the encoded/binary form to an existing buffer
  without an intermediate allocation.
- Two more fuzz seeds for `FuzzParse` (long input, non-ASCII).

## v1.4.1

- Fix inaccurate doc comments incorrectly identifying the overflow year
  as 2262, the overflow year for a 64-bit _nanosecond_ timestamp, not this
  48-bit millisecond one.
- `IsZero` is now the canonical method (matching the `ZeroID` name and the
  stdlib `time.Time`/`reflect.Value` convention for non-nilable value
  types); `IsNil` is documented as an alias, kept for readers coming from
  other ID libraries' "nil sentinel" terminology.

## v1.4.0

- Require Go 1.24+ (committed benchmarks use `testing.B.Loop`).
- Export `ZeroID` (previously the unexported `nilID`); document that it is
  both the nil sentinel and a valid, decodable ID.
- Add `ValueBinary()` to write the 10-byte binary form through
  `driver.Valuer`; document the `Value`/`Scan` asymmetry.
- `Scan` now resets the ID to `ZeroID` when given an unsupported type.
- Add `NewWithTime(t)` for generating an ID with a fixed timestamp (tests,
  backfills, replays); out-of-range timestamps (pre-epoch or beyond the
  6-byte field, ~year 10889) return `ErrTimestampOutOfRange`.
- `cmd/kid`: exit 1 when any supplied ID fails to decode; decode IDs from
  piped stdin (`kid -c N | kid` round-trips); terminal stdin still generates.
- `TestNewUnique`: drop the wall-clock delta assertion that flaked on
  forward clock steps; drift behaviors are covered by the stubbed-clock
  tests.
- Add `BenchmarkUnmarshalJSON`; benchmarks confirm the decode paths are
  allocation-free.
- CI: `actions/checkout@v5`/`setup-go@v5`, `go vet`, `go test -race -count=1`
  on [1.24.x, stable], and a golangci-lint job; `.golangci.yml` migrated to
  the v2 schema (govet `shadow`, documented gosec exclusions for the
  deliberate `math/rand/v2` choice).
- `eval/*` submodules now carry tracked `go.mod`/`go.sum`; `.gitignore`
  covers build artifacts.
- `eval/bench`, `eval/compare`: drop discontinued `betterguid` and
  `google/uuid` in favor of the stdlib `uuid` package; add `sony/sonyflake`
  and `devjefster/GoShortUniqueID`; sonyflake row now encodes the uint64
  properly instead of its string form; eval modules require Go 1.27.
- CI: build and vet the `eval/*` modules; upload coverage to codecov.

## v1.3.1

- `TestNewUnique` rewritten: 10,000 → 100,000 IDs, O(n) duplicate detection,
  strict ordering.
- New tests: `TestNewUniqueParallel` (concurrent ts+seq uniqueness under
  -race), `TestGetTSClockRegression` (wall clock steps backwards),
  `TestGetTSSequenceBorrow` (sequence overflow carries into the timestamp),
  `TestGetTSBurstMonotonic` (saturated burst on a frozen clock), and
  `TestEncodingPreservesOrder` (encoded form preserves byte order).
- README: expanded Uniqueness section with the verification recipes.

## v1.3.0 (2025-03-24)

- `New()` is lock-free and allocation-free: atomic CAS + wait-free
  increment replaces the mutex; trailing bytes from `math/rand/v2` replace
  per-call `crypto/rand`.
- `Compare`/`Sort` consider all 10 bytes, consistent with `==`.
- `UnmarshalJSON` rejects non-string JSON values (bug fix).
- `Scan` accepts the 10-byte binary form.
- Fuzz targets: `FuzzFromString`, `FuzzUnmarshalJSON`, `FuzzFromBytes`.
- `eval/uniqcheck` rewritten: lock-free generation, post-hoc verification.

## v1.2.1 (2025-03-24)

- Add golangci-lint configuration; lint-inspired improvements.
- CI workflow: `go test` on Go 1.23.x and stable, all major OSes.
- Drop minimum required Go version to 1.23.
- Split license files; third-party notices consolidated into NOTICES.
- Updated benchmarks and package comparisons.

## v1.2.0 (2025-03-06)

- Forked from [rid](https://github.com/mwyvr/rid) in favour of kid for true
  k-sortability, with a new ID payload (6-byte ms timestamp + 2-byte
  sequence + 2-byte random) now expected to remain static.
- Improved code coverage and documentation.
