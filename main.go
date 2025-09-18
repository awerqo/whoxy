package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

type options struct {
	query string
	mode  mode
}

func main() {
	opts := getOptions()
	wh := NewWhoxy("", opts.query, opts.mode)
	domains, err := wh.GetDomains(context.Background())
	for d, _ := range domains {
		fmt.Println(d)
	}
	if err != nil {
		slog.Error("run fail", slog.Any("err", err))
	}
}

func getOptions() *options {
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(1)
	}

	o := new(options)
	for _, f := range flag.Args() {
		switch f {
		case "-c":
			o.mode = COMPANY
		case "-e":
			o.mode = EMAIL
		case "-n":
			o.mode = NAME
		case "-k":
			o.mode = KEYWORD
		default:
			o.query = f
		}
	}

	if o.query == "" {
		slog.Error("Empty query")
		os.Exit(1)
	}

	if o.mode == UNSET {
		if strings.Contains(o.query, "@") {
			o.mode = EMAIL
		} else {
			o.mode = COMPANY
		}
	}
	return o
}

func init() {
	binaryName := filepath.Base(os.Args[0])
	flag.Usage = func() {
		fmt.Fprintf(os.Stdout, "Whoxy — reverse whois search\n\n")

		fmt.Fprintf(os.Stdout, "Usage:\n  %s <query> -mode\n", binaryName)
		fmt.Fprintf(os.Stdout, "  tool authodetect company / email mode based on '@' in query\n\n")

		fmt.Fprintf(os.Stdout, "  avalible modes:\n")
		fmt.Fprintf(os.Stdout, "    -c (company)\n")
		fmt.Fprintf(os.Stdout, "    -e (email)\n")
		fmt.Fprintf(os.Stdout, "    -n (name)\n")
		fmt.Fprintf(os.Stdout, "    -k (keyword)\n\n")

		fmt.Fprintf(os.Stdout, "Examples:\n  %s \"Acme Corporation\"\n", binaryName)
		fmt.Fprintf(os.Stdout, "  %s dns@example.com\n", binaryName)
		fmt.Fprintf(os.Stdout, "  %s \"Keyword\" -k\n", binaryName)
	}
}
