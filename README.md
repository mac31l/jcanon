# jcanon

`jcanon` rewrites JSON documents so equal payloads produce identical bytes.
Object keys are sorted, numbers lose exponents and trailing fractional zeros,
and whitespace is fixed. It fits rotated log archives where the same event
arrives from several collectors and needs to be deduplicated.

## Quick start

```sh
go install github.com/mac31l/jcanon@latest
jcanon archive/2024-05-01.json --out /tmp/canonical.json
```

Flags may appear before or after the input path. Pass `-` to read standard
input, and omit `--out` to write to standard output.

## Flags

| Flag | Default | Purpose |
| --- | --- | --- |
| `--out PATH` | stdout | Write the canonical document to PATH |
| `--indent N` | `0` | Indent each nesting level by N spaces (0-8) |
| `--check` | off | Report whether the input is already canonical |
| `--no-normalize-numbers` | off | Keep number literals exactly as written |

## Sample

Input file:

```json
{"seq": 2, "tags": ["rotated", "gzip"], "ts": 1.20e3, "level": "info"}
```

`jcanon --indent 2` output:

```json
{
  "level": "info",
  "seq": 2,
  "tags": [
    "rotated",
    "gzip"
  ],
  "ts": 1200
}
```

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | success, or `--check` found a canonical document |
| `1` | read, decode, or write failure |
| `2` | invalid usage |
| `3` | `--check` found a difference |

## Tests

```sh
go test ./...
```

The suite covers key ordering, number normalisation, indentation, trailing
data rejection, idempotency, and the `--check` exit codes.
