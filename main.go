// Command jcanon rewrites JSON log archive payloads into a canonical form.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mac31l/jcanon/canon"
)

const usageText = `usage: jcanon [flags] <input.json|->

Rewrite a JSON document so equal payloads produce identical bytes.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("jcanon", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outPath := fs.String("out", "", "write the canonical document to this file")
	indent := fs.Int("indent", 0, "indent nested values by this many spaces (0-8)")
	check := fs.Bool("check", false, "print whether the input is already canonical")
	keepNumbers := fs.Bool("no-normalize-numbers", false, "keep number literals exactly as written")
	fs.Usage = func() {
		fmt.Fprint(stderr, usageText)
		fs.PrintDefaults()
	}

	flagArgs, positional := splitArgs(args)
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	if len(positional) != 1 {
		fs.Usage()
		return 2
	}
	if *indent < 0 || *indent > 8 {
		fmt.Fprintln(stderr, "jcanon: --indent must be between 0 and 8")
		return 2
	}

	opts := canon.Options{
		Indent:           strings.Repeat(" ", *indent),
		NormalizeNumbers: !*keepNumbers,
	}

	source, closeSource, err := openInput(positional[0], stdin)
	if err != nil {
		fmt.Fprintf(stderr, "jcanon: %v\n", err)
		return 1
	}
	defer closeSource()

	if *check {
		return runCheck(source, stdout, stderr, opts)
	}
	return runWrite(source, stdout, stderr, opts, *outPath)
}

func runWrite(source io.Reader, stdout, stderr io.Writer, opts canon.Options, outPath string) int {
	var buf bytes.Buffer
	if err := canon.Canonicalize(source, &buf, opts); err != nil {
		fmt.Fprintf(stderr, "jcanon: %v\n", err)
		return 1
	}
	if outPath == "" {
		if _, err := stdout.Write(buf.Bytes()); err != nil {
			fmt.Fprintf(stderr, "jcanon: %v\n", err)
			return 1
		}
		return 0
	}
	if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
		fmt.Fprintf(stderr, "jcanon: %v\n", err)
		return 1
	}
	return 0
}

func runCheck(source io.Reader, stdout, stderr io.Writer, opts canon.Options) int {
	original, err := io.ReadAll(source)
	if err != nil {
		fmt.Fprintf(stderr, "jcanon: %v\n", err)
		return 1
	}
	var buf bytes.Buffer
	if err := canon.Canonicalize(bytes.NewReader(original), &buf, opts); err != nil {
		fmt.Fprintf(stderr, "jcanon: %v\n", err)
		return 1
	}
	if !bytes.Equal(original, buf.Bytes()) {
		fmt.Fprintln(stdout, "not canonical")
		return 3
	}
	fmt.Fprintln(stdout, "canonical")
	return 0
}

func openInput(path string, stdin io.Reader) (io.Reader, func(), error) {
	if path == "-" {
		return stdin, func() {}, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, func() {}, err
	}
	return file, func() { _ = file.Close() }, nil
}

// splitArgs separates flags from positional arguments so the input path may
// appear before or after the flags.
func splitArgs(args []string) ([]string, []string) {
	var flags, positional []string
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if arg == "--" {
			positional = append(positional, args[index+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flags = append(flags, arg)
			if !strings.Contains(arg, "=") && flagTakesValue(arg) && index+1 < len(args) {
				index++
				flags = append(flags, args[index])
			}
			continue
		}
		positional = append(positional, arg)
	}
	return flags, positional
}

func flagTakesValue(arg string) bool {
	switch arg {
	case "--out", "-out", "--indent", "-indent":
		return true
	default:
		return false
	}
}
