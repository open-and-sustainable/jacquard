package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/open-and-sustainable/jacquard"
	"github.com/open-and-sustainable/jacquard/internal/transport"
)

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

func run(args []string, input io.Reader, output, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: jacquard <check|audit-sizes> [-jsonl]; jacquard <validate|schema> [-type input|output|funnel_input|funnel_output]")
		return 2
	}
	if args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprintln(output, "jacquard check: verify evidence for extracted claims; jacquard audit-sizes: audit filtering by size; jacquard validate: validate JSON interfaces; jacquard schema: print an interface schema")
		return 0
	}
	if args[0] == "check" || args[0] == "audit-sizes" {
		return runOperation(args, input, output, stderr)
	}
	if args[0] != "validate" && args[0] != "schema" {
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		return 2
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(stderr)
	kind := flags.String("type", "input", "JSON interface type")
	if err := flags.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, "unexpected positional arguments")
		return 2
	}
	if args[0] == "schema" {
		schema, err := jacquard.Schema(*kind)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		if _, err := output.Write(append(schema, '\n')); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		return 0
	}
	data, err := io.ReadAll(input)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	result := jacquard.ResultFor(jacquard.Validate(string(data), *kind))
	if err := json.NewEncoder(output).Encode(result); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if result.Error != "" {
		return 2
	}
	if !result.Valid {
		return 1
	}
	return 0
}

func runOperation(args []string, input io.Reader, output, stderr io.Writer) int {
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(stderr)
	jsonLines := flags.Bool("jsonl", false, "process one independent JSON request per line")
	if err := flags.Parse(args[1:]); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, "unexpected positional arguments")
		return 2
	}
	operation := jacquard.CheckJSON
	if args[0] == "audit-sizes" {
		operation = jacquard.AuditSizesJSON
	}
	exit := 0
	process := func(data []byte) error {
		envelope, ok := transport.Operation(data, operation)
		if !ok {
			exit = 1
		}
		line := append(envelope, '\n')
		n, err := output.Write(line)
		if err == nil && n != len(line) {
			err = io.ErrShortWrite
		}
		return err
	}
	if !*jsonLines {
		data, err := io.ReadAll(input)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		if err := process(data); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		return exit
	}
	reader := bufio.NewReader(input)
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			line = bytes.TrimSuffix(line, []byte{'\n'})
			line = bytes.TrimSuffix(line, []byte{'\r'})
			if writeErr := process(line); writeErr != nil {
				fmt.Fprintln(stderr, writeErr)
				return 2
			}
		}
		if err == io.EOF {
			return exit
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	}
}
