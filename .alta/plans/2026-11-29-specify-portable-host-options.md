---
title: Specify portable host options and diagnostics
status: done
created: 2026-11-29
summary: Resolve task 6mxx by specifying a portable MaxDepth range, the cycle-closing import location, and the guarantees for optional clocks and multi-input helpers.
---

# Specify portable host options and diagnostics

Source task `6mxx` is complete.

## Current state

| Topic | Finding |
| --- | --- |
| `MaxDepth` | §11 defines the default and the evaluation error. It leaves the option's valid values open. .NET accepts any `int`. TypeScript also accepts fractions and non-finite values, and `NaN` and positive infinity bypass the depth check. Go uses the default for nonpositive values. Python accepts 0 through 100,000, Java accepts 1 through 100,000, and Rust accepts the full `usize` range. TypeScript has a public API regression test at 1,000,000. |
| Clock | §12 specifies the engine's no-clock behavior. Python exposes it via `Options(clock=None)` at runtime, but its annotation still says `Clock`. The other five public APIs provide a clock. |
| Circular imports | §9.11 gives the error text and the general rule for errors in modules. All six binding suites already check the identity and position of the directive that closes an indirect cycle and of a direct self-import. The shared corpus checks that these cases fail binding. |
| Multi-input helpers | .NET and TypeScript expose async helpers, Java and Go expose reader-based helpers, and Python exposes sync and async helpers for value streams. All five can reuse an expression parsed with custom options. Rust documents a parse-once loop. §12 already requires independent evaluations when a host takes multiple inputs. |

## Proposed contract

- **Depth.** Require every host API to support integer limits from 1 through 100,000 inclusive, with 1,000 as the default. Hosts may document finite integer extensions outside that portable range, limited to zero and values above 100,000. If a host accepts zero as an actual limit, the first active jqlite-defined call exceeds it. Go keeps zero as the omitted-option sentinel and resolves it to 1,000. Reject negative, fractional and non-finite values at the host boundary wherever those values can be supplied. A valid limit is enforced with the existing catchable `Maximum call depth exceeded` error. This keeps existing nonnegative integer configurations, including TypeScript's tested high limits. It changes callers that rely on negative values or on TypeScript's permissive handling of invalid numbers.
- **Clock.** The public API may expose an explicit no-clock setting. When the engine receives no clock, `now` raises the specified catchable error and the local zone is UTC with no abbreviation. Keep the existing default clocks. Correct Python's annotation to `Clock | None` and cover its public no-clock path, coordinating that item with task `3fts`.
- **Cycles.** Use the identity of the already-loading target in `circular import of <identity>`. Use the containing module's identity and the source line and column of the `import` or `include` keyword on the edge that closes the cycle. For a direct self-import, both identities are the same.
- **Multi-input helpers.** Treat availability, sync or async shape, and text decoding as public API choices. Where a helper accepts a sequence, each value starts an evaluation with fresh state, outputs retain input order, and bare `halt` ends only the current value's evaluation. Keep the existing way to supply options through a parsed expression, including in Python. The documented Rust loop satisfies the same evaluation model.

## Implementation checklist

- [x] Update [the spec](../../spec/jqlite.md) first. Record the cycle position in §9.11, the portable depth domain and validation in §§11–12, and the clock and multi-input contracts in §12.
- [x] Strengthen the existing indirect-cycle fixture in [cycle2.jq](../../spec/tests/modules/cycle2.jq) by putting its closing directive on an indented line after the first. Update the six existing binding tests to assert the new line and column and keep the self-import check. Keep the existing shared failure cases. The corpus format checks failure and selected message text, while the binding tests assert module identity and coordinates.
- [x] Validate .NET's depth option at the public options boundary with an argument-range error. Validate TypeScript values with a safe-integer and nonnegative check on every public construction path, preserving omitted options and the large valid limits. Validate Go negatives in `ParseWithOptions` before binding, using a host configuration error. Keep the current Python, Java and Rust ranges. Leave the interpreter's depth counting and stack guards as they are.
- [x] Add or extend host tests for the omitted default, the existing zero behavior, accepted portable endpoints and applicable invalid inputs. Check that a small positive limit still allows a call at the limit and yields the catchable depth error on the next call. Preserve the existing small-stack and large-depth tests. Test host option validation through public entry points, including TypeScript's JavaScript-callable boundary.
- [x] Type and document Python's `Options(clock=None)`. Test through `parse` or `evaluate` that `try now catch .` yields the specified error, `localtime` agrees with `gmtime`, and `strflocaltime` renders `+0000` and `+00`. Reuse the existing core fallback.
- [x] Update the affected public API comments, port READMEs and website pages for depth, clocks, modules and JSON Lines, including the Go zero sentinel and the formerly accepted negatives. Record the compatibility changes in the release notes. Use the shared contract in the spec and document only the actual APIs in each language guide.
- [x] Run targeted option, binding and multi-input tests, then the reference and all five port suites listed in [the porting guide](../../docs/porting.md#5-the-ports), including .NET formatting and both conformance paths. Build the docs and check the affected pages. Close `6mxx` after verification and record the Python item in `3fts` if this plan implements it.

## Verification

- Targeted host options, binding diagnostics and multi-input tests passed.
- The reference ran 3,588 tests, including public and core conformance. Both .NET formatting checks passed.
- Go generation and tests passed. Java packaged with 3,595 passing tests. Python passed 2,559 tests. Rust tests, Clippy and formatting passed. TypeScript passed 2,669 tests and both type checks.
- The website built and 25 rendered pages passed content checks. The Python clock item is checked in the 3fts task file.
