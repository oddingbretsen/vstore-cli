package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "vstore:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer, errOut io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: vstore <put|get|search|list> [flags]")
	}
	command := args[0]
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(errOut)
	storePath := fs.String("store", "vectors.jsonl", "path to JSONL store")
	limit := fs.Int("limit", 5, "maximum search results")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	store := NewStore(*storePath)
	switch command {
	case "put":
		if fs.NArg() != 2 {
			return fmt.Errorf("usage: vstore put <id> <vector.json>")
		}
		vec, err := readVectorFile(fs.Arg(1))
		if err != nil {
			return err
		}
		if err := store.Put(fs.Arg(0), vec); err != nil {
			return err
		}
		fmt.Fprintf(out, "stored %s\n", fs.Arg(0))
		return nil
	case "get":
		if fs.NArg() != 1 {
			return fmt.Errorf("usage: vstore get <id>")
		}
		rec, ok, err := store.Get(fs.Arg(0))
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("id not found: %s", fs.Arg(0))
		}
		return json.NewEncoder(out).Encode(rec)
	case "search":
		if fs.NArg() != 1 {
			return fmt.Errorf("usage: vstore search <vector.json>")
		}
		vec, err := readVectorFile(fs.Arg(0))
		if err != nil {
			return err
		}
		matches, err := store.Search(vec, *limit)
		if err != nil {
			return err
		}
		if len(matches) == 0 {
			fmt.Fprintln(out, "no matches")
			return nil
		}
		for _, match := range matches {
			fmt.Fprintf(out, "%s\t%.4f\n", match.ID, match.Score)
		}
		return nil
	case "list":
		if fs.NArg() != 0 {
			return fmt.Errorf("usage: vstore list")
		}
		records, err := store.All()
		if err != nil {
			return err
		}
		for _, rec := range records {
			fmt.Fprintln(out, rec.ID)
		}
		return nil
	default:
		return fmt.Errorf("unknown command: %s", command)
	}
}

func readVectorFile(path string) ([]float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseVectorJSON(data)
}
