package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"text/template"
)

func replace(r io.Reader, w io.Writer, data any) error {
	src, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	tmpl, err := template.New("").Parse(string(src))
	if err != nil {
		return err
	}

	return tmpl.Execute(w, data)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func main() {
	input := flag.String("i", "", "input template file (default: stdin)")
	output := flag.String("o", "", "output file (default: stdout)")
	dataFile := flag.String("d", "", "JSON data file (mutually exclusive with <json> argument)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: gotmpl [-i input-file] [-o output-file] -d <json-file>")
		fmt.Fprintln(os.Stderr, "       gotmpl [-i input-file] [-o output-file] <json>")
		fmt.Fprintln(os.Stderr)
		flag.PrintDefaults()
	}
	flag.Parse()

	args := flag.Args()
	if *dataFile != "" && len(args) > 0 {
		fmt.Fprintln(os.Stderr, "error: -d and <json> argument are mutually exclusive")
		fmt.Fprintln(os.Stderr)
		flag.Usage()
		os.Exit(2)
	}
	if *dataFile == "" && len(args) == 0 {
		flag.Usage()
		os.Exit(2)
	}

	var data any
	if *dataFile != "" {
		f, err := os.Open(*dataFile)
		if err != nil {
			fatal(err)
		}
		defer f.Close()
		if err := json.NewDecoder(f).Decode(&data); err != nil {
			fatal(err)
		}
	} else {
		if err := json.Unmarshal([]byte(args[0]), &data); err != nil {
			fatal(err)
		}
	}

	r := io.Reader(os.Stdin)
	if *input != "" && *input != "-" {
		f, err := os.Open(*input)
		if err != nil {
			fatal(err)
		}
		defer f.Close()
		r = f
	}

	w := io.Writer(os.Stdout)
	if *output != "" && *output != "-" {
		f, err := os.Create(*output)
		if err != nil {
			fatal(err)
		}
		defer f.Close()
		w = f
	}

	if err := replace(r, w, data); err != nil {
		fatal(err)
	}
}
