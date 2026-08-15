package canon_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/mac31l/jcanon/canon"
)

func render(t *testing.T, input string, opts canon.Options) string {
	t.Helper()
	var out bytes.Buffer
	if err := canon.Canonicalize(strings.NewReader(input), &out, opts); err != nil {
		t.Fatalf("Canonicalize(%s): %v", input, err)
	}
	return out.String()
}

func TestCanonicalizeSortsObjectKeys(t *testing.T) {
	got := render(t, `{"z":1,"a":{"y":true,"b":null}}`, canon.DefaultOptions())
	want := `{"a":{"b":null,"y":true},"z":1}` + "\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCanonicalizeNormalizesNumbers(t *testing.T) {
	got := render(t, `[1e3, 1.50, -0.0, 2.5e-2]`, canon.DefaultOptions())
	want := `[1000,1.5,0,0.025]` + "\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCanonicalizeKeepsRawNumbers(t *testing.T) {
	got := render(t, `{"n": 1.50e2}`, canon.Options{})
	want := `{"n":1.50e2}` + "\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCanonicalizeIndentsNestedValues(t *testing.T) {
	opts := canon.Options{Indent: "  ", NormalizeNumbers: true}
	got := render(t, `{"b":[1,2],"a":{}}`, opts)
	want := "{\n  \"a\": {},\n  \"b\": [\n    1,\n    2\n  ]\n}\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCanonicalizeIsIdempotent(t *testing.T) {
	once := render(t, `{"b": [1, {"d": 2, "c": 3}], "a": "x"}`, canon.DefaultOptions())
	twice := render(t, once, canon.DefaultOptions())
	if once != twice {
		t.Fatalf("second pass changed output: %q then %q", once, twice)
	}
}

func TestCanonicalizeRejectsTrailingData(t *testing.T) {
	var out bytes.Buffer
	err := canon.Canonicalize(strings.NewReader(`{"a":1} {"b":2}`), &out, canon.DefaultOptions())
	if !errors.Is(err, canon.ErrTrailingData) {
		t.Fatalf("err = %v, want ErrTrailingData", err)
	}
}

func TestCanonicalizeRejectsBrokenInput(t *testing.T) {
	var out bytes.Buffer
	if err := canon.Canonicalize(strings.NewReader(`{"a":`), &out, canon.DefaultOptions()); err == nil {
		t.Fatal("expected an error for truncated input")
	}
}
