---
name: jqlite
description: Use when querying, filtering, transforming, or streaming JSON / JSONL with the JQLite .NET package (Jq, JqExpression, JqOptions, JqResolver, host variables, JqException handling, or upgrading from Devlooped.JQSharp 1.x).
---

# JQLite (.NET)

JQLite (`JQLite` NuGet package, `using JQLite;`) is the .NET reference implementation of the **jqlite** profile of jq 1.8. It targets `net8.0`+, has zero external package dependencies, is trimmable and Native AOT compatible (`IsAotCompatible`), and operates directly on `System.Text.Json.JsonElement`.

## Core API (`Jq` and `JqExpression`)

### One-shot evaluation

```csharp
using System.Text.Json;
using JQLite;

using var doc = JsonDocument.Parse("""{"name":"Alice","age":30}""");
IReadOnlyList<JsonElement> results = Jq.Evaluate(".name", doc.RootElement);
```

- `Jq.Evaluate(string expression, JsonElement input, IReadOnlyDictionary<string, JsonElement>? variables = null)` parses with default options and eagerly returns all outputs as `IReadOnlyList<JsonElement>`.
- Returned `JsonElement` values are detached from the input `JsonDocument` (safe to use after `doc.Dispose()`).
- An empty or whitespace/comment-only expression evaluates as `.` (identity).

### Parse once, evaluate many times

`Jq.Parse` compiles and validates syntax, function/label bindings, and `import`/`include` modules once into an immutable, thread-safe `JqExpression`:

```csharp
JqExpression filter = Jq.Parse(".users[] | select(.active) | .name");
IReadOnlyList<JsonElement> names = filter.Evaluate(doc.RootElement);
```

Overloads (no argument may be `null`):
- `Jq.Parse(string expression)`
- `Jq.Parse(string expression, JqOptions options)`
- `Jq.Parse(string expression, JqResolver resolver)` (equivalent to `new JqOptions { Resolver = resolver }`)

A single `JqExpression` can be evaluated concurrently across threads (`Parallel.For`, etc.); each evaluation owns its own runtime state.

### Streaming results & early stop

Use the callback overload of `JqExpression.Evaluate` for generators (`range`, `recurse`), infinite streams, or taking only the first N outputs:

```csharp
var multiples = new List<int>();
Jq.Parse("range(.limit) | select(. % 7 == 0)").Evaluate(doc.RootElement, result =>
{
    multiples.Add(result.GetInt32());
    return multiples.Count < 3; // returning false stops evaluation without error
});
```

Difference on runtime errors:
- List-returning `Evaluate(input, variables)`: throws `JqException` with no results returned.
- Callback `Evaluate(input, onResult, variables)`: earlier outputs have already been passed to `onResult` before `JqException` is thrown. Exceptions thrown by `onResult` propagate unchanged.

### Async JSON Lines (`Jq.EvaluateAsync`)

```csharp
await foreach (var result in Jq.EvaluateAsync(expression, jsonElements, variables, cancellationToken))
    Console.WriteLine(result.GetRawText());
```

- Overloads accept either `string expression` (parsed when enumeration starts) or a pre-parsed `JqExpression`.
- Each `JsonElement` in `IAsyncEnumerable<JsonElement>` is evaluated independently (`halt` stops only that element; jqlite has no `input`/`inputs` builtins).
- For Native AOT or trimmed apps (or .NET 8 without STJ 9+), read lines with `File.ReadLinesAsync` + `JsonDocument.Parse` + `doc.RootElement.Clone()` rather than reflection-based `JsonSerializer.DeserializeAsyncEnumerable<JsonElement>`.
- `cancellationToken` cancels reading the input sequence; it does not interrupt an in-flight single-element evaluation.

## Host Variables

Pass `IReadOnlyDictionary<string, JsonElement>? variables` to `Jq.Evaluate`, `JqExpression.Evaluate`, or `Jq.EvaluateAsync` (like jq `--argjson`):

- Keys must match `[A-Za-z_][A-Za-z0-9_]*` without `$` (e.g. `"root"` binds `$root`). `"ENV"` is forbidden (`ArgumentException`; use `JqOptions.Environment`). Invalid keys throw `ArgumentException` before evaluation starts.
- Unbound `$name` references are checked at evaluation time (not parse time). Missing variables raise the catchable runtime error `$name is not defined` (use `try $x catch default` or `$x? // default`).
- Lexical `as $name` bindings and `def f($name): ...` parameters shadow host variables.
- Values are converted once per evaluation, so caller `JsonDocument`s can be disposed once `Evaluate` returns.

## `JqOptions`

Options are `init`-only, read when `Jq.Parse` is called, and apply to every evaluation of the resulting `JqExpression`:

| Property | Default | Behavior |
| --- | --- | --- |
| `Resolver` | `null` | `JqResolver` for `import`, `include`, and `modulemeta`. When `null`, no modules exist. |
| `Environment` | `null` | `$ENV` and `env` dictionary (key order preserved, copied at parse time). `null` reads process environment on first use; pass an empty dictionary to isolate untrusted filters. |
| `TimeProvider` | `TimeProvider.System` | Clock for `now` (`GetUtcNow()`) and local time zone (`LocalTimeZone`) for `localtime`, `strflocaltime`, `%z`, `%Z`. Note: .NET lacks zone abbreviations, so `%Z` prints the offset (e.g. `-03`) in local time and `UTC` in `strftime`. |
| `MaxDepth` | `1000` | Maximum active nested calls to jq-defined functions (`0..int.MaxValue`; negative throws `ArgumentOutOfRangeException`). No tail-call elimination. Never overflows the .NET stack; exceeding raises catchable `Maximum call depth exceeded`. |
| `Debug` | `null` | `Action<JsonElement>?` called synchronously on the evaluating thread for `debug` and `debug(msgs)` with the raw value (not wrapped in `["DEBUG:", ...]`). |
| `Stderr` | `null` | `Action<JsonElement>?` called synchronously on the evaluating thread for `stderr`. |

## Modules (`JqResolver`)

Code modules (`import "path" as alias;` / `include "path";`) and data modules (`import "path" as $name;` — whitespace-separated JSON values bound as an array) are resolved once per canonical path during `Jq.Parse` (and at runtime by `modulemeta`, which may run concurrently):

- `JqFileResolver(string baseDirectory)`: resolves paths relative to the importing module (or `BaseDirectory` for the top-level expression), appending `.jq` (code) or `.json` (data) when no extension is present. Thread-safe.
- `JqResourceResolver(Assembly assembly, string? prefix = null)`: reads embedded resources, replacing `/` and `\` with `.` and appending `.jq` / `.json` if missing (case-insensitive ordinal suffix check). Thread-safe.
- Custom `JqResolver`: implement `GetCanonicalPath(string path, JqModuleKind kind, JsonElement? metadata, string? fromPath)` (return `null` if not found) and `Open(string canonicalPath)` returning a `TextReader`. Must be thread-safe if `modulemeta` may be used concurrently.
- `JqException`, `IOException`, and `UnauthorizedAccessException` thrown by a resolver become `JqParseException` at parse time or catchable runtime errors in `modulemeta`.

## Errors & Exceptions

All jq errors derive from `JqException`:

- `JqParseException` (`Line`, `Column`, `Value == null`): thrown by `Jq.Parse` (and `Jq.Evaluate(string, ...)`) for syntax errors, undefined functions/labels/modules, circular imports, or nesting > 1000. Module errors include the canonical path.
- `JqHaltException` (derives from `JqException`; **catch before `JqException`**): thrown when `halt_error` or `halt_error(code)` runs, carrying `Value` and `ExitCode` (default `5`). Not catchable by `try`. (`halt` ends evaluation normally, keeping prior outputs.)
- `JqException`: thrown for uncaught runtime errors. `Value` holds the `JsonElement?` error value; `Message` is the string value itself, or `<json> (not a string)` for non-strings.
- Inside expressions, `try ... catch ...` and `?` catch runtime errors (including `$name is not defined` and `Maximum call depth exceeded`), preserving outputs emitted before the error, and do not catch `halt`, `halt_error`, or `break`.

## Values & jqlite Profile Differences

- `default(JsonElement)` (`JsonValueKind.Undefined`) is read as `null`.
- Numbers are IEEE 754 doubles (integers exact up to `2^53`). Results use canonical JSON formatting (`1.0` -> `1`, `NaN` -> `null`, `±Infinity` -> `±1.7976931348623157e+308`).
- Strings index and measure by Unicode code points; lone surrogates become `U+FFFD`.
- Objects preserve key insertion order; duplicate input keys keep the last value at the first key's position.
- Regex uses the portable jqlite engine: no lookaround, backreferences, or inline flags; `\d`, `\w`, `\s`, `\b` are ASCII; the `i` flag folds ASCII letters only.
- `input`, `inputs`, `get_search_list`, `get_jq_origin`, and `get_prog_origin` are not included; `input_filename` is `null`.

## Upgrading from `Devlooped.JQSharp` 1.x

- Package ID changed from `Devlooped.JQSharp` to `JQLite`; namespace changed from `Devlooped` to `JQLite`.
- `Evaluate` returns `IReadOnlyList<JsonElement>` eagerly (instead of lazy `IEnumerable<JsonElement>`); use the callback overload for streaming.
- `Jq.Parse` no longer accepts `null` resolver; use `Jq.Parse(expr)`, `Jq.Parse(expr, resolver)`, or `Jq.Parse(expr, options)`.
- `Jq.EvaluateAsync` takes `variables` as the 3rd argument; pass `cancellationToken:` by name if omitting variables.
- `JqResolver` replaced `Resolve`/`GetCanonicalPath(path, fromPath)` with abstract `GetCanonicalPath(path, kind, metadata, fromPath)` and `Open(canonicalPath)`.
- `halt_error` throws `JqHaltException`; `halt` finishes normally keeping prior outputs; empty expressions evaluate as `.`.
