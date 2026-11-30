package jqlite_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/devlooped/jqlite/go"
)

func TestLinesEvaluatesEachValueAlone(t *testing.T) {
	input := strings.NewReader("{\"a\":1}\n\n{\"a\":2}\r\n3\n")
	var seen []string
	for v, err := range jqlite.EvaluateLines(".a? // ., halt, 9", input, nil) {
		if err != nil {
			t.Fatal(err)
		}
		seen = append(seen, jqlite.ToJSON(v))
	}
	same(t, []string{"1", "2", "3"}, seen)
}

func TestLinesStopsAtTheFirstError(t *testing.T) {
	var seen []string
	var last error
	for v, err := range jqlite.EvaluateLines(".a", strings.NewReader("{\"a\":1}\n[1]\n{\"a\":3}\n"), nil) {
		if err != nil {
			last = err
			continue
		}
		seen = append(seen, jqlite.ToJSON(v))
	}
	same(t, []string{"1"}, seen)
	if last == nil || !strings.Contains(last.Error(), "Cannot index array") {
		t.Errorf("%v", last)
	}

	for _, err := range jqlite.EvaluateLines(".", strings.NewReader("1\n{x\n"), nil) {
		if err != nil {
			if !strings.Contains(err.Error(), "line 2") {
				t.Errorf("%v", err)
			}
		}
	}
}

func TestLinesValidatesVariablesBeforeReading(t *testing.T) {
	for _, reader := range []io.Reader{strings.NewReader(""), readFunc(func([]byte) (int, error) {
		t.Fatal("read before variable validation")
		return 0, io.EOF
	})} {
		for _, name := range []string{"ENV", "$x"} {
			count := 0
			for v, err := range jqlite.EvaluateLines(".", reader, map[string]jqlite.Value{name: jqlite.Null}) {
				count++
				if v.Kind() != jqlite.KindNull {
					t.Fatalf("expected null with the validation error, got %s", jqlite.ToJSON(v))
				}
				var variableError *jqlite.VariableError
				if !errors.As(err, &variableError) || variableError.Name != name {
					t.Fatalf("expected a VariableError for %q, got %v", name, err)
				}
			}
			if count != 1 {
				t.Fatalf("expected one result, got %d", count)
			}
		}
	}
}

func TestLinesUsesVariablesOnEachLine(t *testing.T) {
	var seen []string
	for v, err := range jqlite.EvaluateLines(". + $x", strings.NewReader("1\n2\n"), map[string]jqlite.Value{"x": jqlite.Number(10)}) {
		if err != nil {
			t.Fatal(err)
		}
		seen = append(seen, jqlite.ToJSON(v))
	}
	same(t, []string{"11", "12"}, seen)
}

func TestLinesStopsReadingWhenTheLoopBreaks(t *testing.T) {
	reads := 0
	reader := readFunc(func(buffer []byte) (int, error) {
		reads++
		if reads > 1 {
			t.Fatal("read beyond the first line")
		}
		return copy(buffer, "1\n"), nil
	})
	count := 0
	for _, err := range jqlite.MustParse("range(1000)").Lines(reader, nil) {
		if err != nil {
			t.Fatal(err)
		}
		count++
		if count == 5 {
			break
		}
	}
	if count != 5 || reads != 1 {
		t.Errorf("got %d results in %d reads", count, reads)
	}
}

type readFunc func([]byte) (int, error)

func (read readFunc) Read(buffer []byte) (int, error) { return read(buffer) }
