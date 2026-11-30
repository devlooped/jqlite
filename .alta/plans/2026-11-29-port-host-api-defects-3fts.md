---
title: Fix the port host API defects in task 3fts
status: done
created: 2026-11-29
summary: Close the confirmed host API gaps in Java, Go, Rust and TypeScript and document the .NET resolver. Keep the shared jqlite language behavior and corpus expectations unchanged.
---

# Fix the port host API defects in task 3fts

## What is still open

| Port | Finding |
| --- | --- |
| Python | [Options.clock](../../python/jqlite/options.py#L67) is typed as `Clock`. A public API probe with `clock=None` produced the documented `now` error and UTC `localtime`. |
| Java | [JqResourceResolver](../../java/src/main/java/com/devlooped/jqlite/JqResourceResolver.java#L46) and the [.NET resource resolver](../../dotnet/JQLite/JqResourceResolver.cs#L36) both append the suffix for the directive's kind when it is missing. For a code include of `x.json` both look up `x.json.jq`. Their API comments are ambiguous. Java matches the suffix case-sensitively and .NET uses ordinal case-insensitive matching, so `include "x.JQ"` produces different candidates. The Java website already describes the kind-specific rule. |
| Go | [Array and object constructors](../../go/value.go#L59) accept items or members, leaving no direct way to wrap a container returned by methods such as `Append` or `Set`. [Lines](../../go/lines.go#L20) reaches name validation only after consuming and parsing its first nonblank input. |
| Rust | [JqHandler](../../rust/src/jq_options.rs#L11) is absent from the crate root exports. The [numeric conversions](../../rust/src/json.rs#L38) cover only `i32` and `f64`. Values and containers lack `PartialEq`, and containers and expressions lack `Debug`. [JqObject::from_owned](../../rust/src/values/jq_object.rs#L93) accepts duplicates despite its documented precondition. The checked `from_entries` constructor already gives duplicate keys their first position and last value. |
| TypeScript | [JsonInput](../../typescript/src/json/jsonValueAdapter.ts#L25) excludes `undefined` array elements even though the adapter turns them into `null`. |

## Decisions

- **Java suffix case.** Keep case-sensitive suffix recognition. Clarify the kind-specific suffix rule in both resolver comments and document the case handling of each implementation.
- **Rust numeric conversions.** Add `From` implementations for `i64`, `u32`, `u64`, `usize` and `f32`. Document the exact set of supported conversions and possible rounding of large integers to `f64`.
- **Rust object constructor.** Keep `JqObject::from_owned` public and give duplicate keys the same behavior as `from_entries`. The first occurrence sets the position and the last sets the value.
- **Rust traits.** Add `Debug` to parsed expressions. Apply §4.2 `PartialEq` to values, arrays and objects.

## Implementation and verification

**Python handoff.** Task `6mxx` covers the `Options(clock=None)` annotation, documentation, and regression tests.

- [x] **Java and .NET** Clarify the resource-resolver API comments and document each implementation's suffix-case rule. Cover an omitted suffix, an explicit matching suffix, an opposite-kind suffix and an uppercase suffix with resolver tests.
- [x] **Go** Add typed `FromArray` and `FromObject` wrappers. Normalize nil and zero containers to canonical empty containers. Preserve valid container storage and ensure object keys introduced through `Set` follow the same UTF-8 rule as `NewObject`. Share variable-name validation with direct evaluation and run it once when the JSON Lines iterator starts, before reading. Test container round trips, empty and unread streams with invalid variables, valid variables on multiple lines and early termination. Update the README and API and values guides.
- [x] **Rust** Export `JqHandler`, add the five numeric conversions and normalize duplicate keys in `JqObject::from_owned` using the same logic as `from_entries`. Delegate value and container `PartialEq` to the existing §4.2 implementation, including NaN and object key order. Format containers through the existing stack-safe value formatter and give expressions a manual `Debug` summary that omits host values and callbacks. Verify these changes through the public crate API, including duplicate-key behavior and deep container comparisons. Update the README and API guide.
- [x] **TypeScript** Allow `undefined` inside readonly input arrays and align the adapter's array type and the values guide. Use a typed public API test that converts nested `undefined` elements to `null`. Preserve the current top-level, object-property and map types.
- [x] Run the affected host API tests and each port's normal suite, including TypeScript's type check. Run the .NET resolver tests for the documented behavior. Replace the website notes for resolved limitations with the supported API behavior.

  Verified the Java, Go, Rust and TypeScript suites, TypeScript's type check, Rust Clippy and formatting, targeted Go host tests, and the 19 .NET resolver tests. Both .NET formatting checks passed.
