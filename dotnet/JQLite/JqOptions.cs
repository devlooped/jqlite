using System.Text.Json;

namespace JQLite;

/// <summary>What an expression takes from its host besides the input and the variables: modules, <c>$ENV</c>, the clock, the depth limit and the handlers of <c>debug</c> and <c>stderr</c>.</summary>
/// <remarks>Options are read when the expression is parsed (<see cref="Jq.Parse(string, JqOptions)"/>) and apply to every evaluation of it.</remarks>
public sealed class JqOptions
{
    readonly int maxDepth = 1000;

    /// <summary>Resolves <c>import</c> and <c>include</c> directives and <c>modulemeta</c>; without one, no module exists.</summary>
    public JqResolver? Resolver { get; init; }

    /// <summary>
    /// The variables of <c>$ENV</c> and <c>env</c>, in this order. When <see langword="null"/> (the default),
    /// the process environment, read when an evaluation first uses <c>$ENV</c>.
    /// </summary>
    public IReadOnlyDictionary<string, string>? Environment { get; init; }

    /// <summary>The source of <c>now</c> and of the local time zone (<c>localtime</c>, <c>strflocaltime</c>, <c>%z</c>, <c>%Z</c>).</summary>
    public TimeProvider TimeProvider { get; init; } = TimeProvider.System;

    /// <summary>
    /// The maximum number of calls of jq-defined functions active at once (spec §11). Defaults to
    /// 1000. Zero disallows all jq-defined calls. A call past the limit raises the catchable error
    /// <c>Maximum call depth exceeded</c>.
    /// </summary>
    /// <exception cref="ArgumentOutOfRangeException">The assigned limit is negative.</exception>
    public int MaxDepth
    {
        get => maxDepth;
        init
        {
            ArgumentOutOfRangeException.ThrowIfNegative(value, nameof(MaxDepth));
            maxDepth = value;
        }
    }

    /// <summary>
    /// Receives the value of each <c>debug</c> (its input) and each message of <c>debug(msgs)</c>, as
    /// is: on the input <c>1</c>, <c>debug, debug("m")</c> gives the handler <c>1</c>, then <c>"m"</c>.
    /// (The jq command line writes each to its standard error wrapped as <c>["DEBUG:",1]</c>; the
    /// handler gets the value without the wrapper.) Without one, the values are dropped.
    /// </summary>
    public Action<JsonElement>? Debug { get; init; }

    /// <summary>
    /// Receives the input of each <c>stderr</c>, as is (the jq command line writes it to its standard
    /// error as compact JSON). Without one, the values are dropped.
    /// </summary>
    public Action<JsonElement>? Stderr { get; init; }
}
