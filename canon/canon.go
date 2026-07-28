// Package canon rewrites JSON documents into a stable canonical form so that
// equal payloads compare byte for byte.
package canon

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"sort"
	"strings"
)

// ErrTrailingData reports a second top-level value in the same document.
var ErrTrailingData = errors.New("canon: trailing data after top-level value")

// Options controls the normalisation steps applied to a document.
type Options struct {
	// Indent is written once per nesting level. Empty keeps output on one line.
	Indent string
	// NormalizeNumbers rewrites number literals into plain decimal notation.
	NormalizeNumbers bool
}

// DefaultOptions returns the settings the jcanon command uses by default.
func DefaultOptions() Options {
	return Options{NormalizeNumbers: true}
}

// Canonicalize reads one JSON value from r and writes its canonical form to w.
// The output always ends with a single newline.
func Canonicalize(r io.Reader, w io.Writer, opts Options) error {
	decoder := json.NewDecoder(r)
	decoder.UseNumber()

	var value any
	if err := decoder.Decode(&value); err != nil {
		return fmt.Errorf("canon: decode: %w", err)
	}
	if err := ensureEOF(decoder); err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := writeValue(&buf, value, opts, 0); err != nil {
		return err
	}
	buf.WriteByte('\n')
	if _, err := w.Write(buf.Bytes()); err != nil {
		return fmt.Errorf("canon: write: %w", err)
	}
	return nil
}

// NormalizeNumber rewrites a JSON number literal into plain decimal notation.
// Exponents are expanded and trailing fractional zeros are dropped.
func NormalizeNumber(literal string) (string, error) {
	rat, ok := new(big.Rat).SetString(literal)
	if !ok {
		return "", fmt.Errorf("canon: invalid number %q", literal)
	}
	if rat.IsInt() {
		return rat.Num().String(), nil
	}
	approx := new(big.Float).SetPrec(256).SetRat(rat)
	return approx.Text('f', -1), nil
}

func ensureEOF(decoder *json.Decoder) error {
	var extra any
	err := decoder.Decode(&extra)
	switch {
	case errors.Is(err, io.EOF):
		return nil
	case err == nil:
		return ErrTrailingData
	default:
		return fmt.Errorf("canon: decode: %w", err)
	}
}

func writeValue(buf *bytes.Buffer, value any, opts Options, depth int) error {
	switch typed := value.(type) {
	case nil:
		buf.WriteString("null")
	case bool:
		if typed {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case string:
		encoded, err := json.Marshal(typed)
		if err != nil {
			return fmt.Errorf("canon: encode string: %w", err)
		}
		buf.Write(encoded)
	case json.Number:
		text := typed.String()
		if opts.NormalizeNumbers {
			normalized, err := NormalizeNumber(text)
			if err != nil {
				return err
			}
			text = normalized
		}
		buf.WriteString(text)
	case []any:
		return writeArray(buf, typed, opts, depth)
	case map[string]any:
		return writeObject(buf, typed, opts, depth)
	default:
		return fmt.Errorf("canon: unsupported value of type %T", value)
	}
	return nil
}

func writeArray(buf *bytes.Buffer, items []any, opts Options, depth int) error {
	if len(items) == 0 {
		buf.WriteString("[]")
		return nil
	}
	buf.WriteByte('[')
	for index, item := range items {
		if index > 0 {
			buf.WriteByte(',')
		}
		writeBreak(buf, opts, depth+1)
		if err := writeValue(buf, item, opts, depth+1); err != nil {
			return err
		}
	}
	writeBreak(buf, opts, depth)
	buf.WriteByte(']')
	return nil
}

func writeObject(buf *bytes.Buffer, members map[string]any, opts Options, depth int) error {
	if len(members) == 0 {
		buf.WriteString("{}")
		return nil
	}
	keys := make([]string, 0, len(members))
	for key := range members {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	buf.WriteByte('{')
	for index, key := range keys {
		if index > 0 {
			buf.WriteByte(',')
		}
		writeBreak(buf, opts, depth+1)
		encoded, err := json.Marshal(key)
		if err != nil {
			return fmt.Errorf("canon: encode key: %w", err)
		}
		buf.Write(encoded)
		buf.WriteByte(':')
		if opts.Indent != "" {
			buf.WriteByte(' ')
		}
		if err := writeValue(buf, members[key], opts, depth+1); err != nil {
			return err
		}
	}
	writeBreak(buf, opts, depth)
	buf.WriteByte('}')
	return nil
}

func writeBreak(buf *bytes.Buffer, opts Options, depth int) {
	if opts.Indent == "" {
		return
	}
	buf.WriteByte('\n')
	buf.WriteString(strings.Repeat(opts.Indent, depth))
}
