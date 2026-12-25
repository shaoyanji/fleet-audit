package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

var version = "0.1.0"

const usage = `usage:
  fleet-audit run [--events F] [--notes F] [--inventory F] [--repo DIR] [--json] [--html PATH]
  fleet-audit explain [bagua-name]
  fleet-audit version
exit: 0 when no tension and no schema_error; 1 otherwise; 2 on usage error
`

func main() { os.Exit(cli(os.Args[1:], os.Stdout, os.Stderr)) }

func cli(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "run":
		return runCmd(args[1:], stdout, stderr)
	case "explain":
		name := ""
		if len(args) > 1 {
			name = args[1]
		}
		if err := WriteExplain(stdout, name); err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 2
		}
		return 0
	case "version", "--version":
		fmt.Fprintln(stdout, "fleet-audit "+version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "unknown command %q\n%s", args[0], usage)
	return 2
}

func runCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var o InputOptions
	var asJSON bool
	var htmlPath string
	fs.StringVar(&o.Events, "events", "", "xs turn events (JSON array or NDJSON)")
	fs.StringVar(&o.Notes, "notes", "", "notes (JSON)")
	fs.StringVar(&o.Inventory, "inventory", "", "inventory.toml")
	fs.StringVar(&o.Repo, "repo", "", "git checkout directory")
	fs.BoolVar(&asJSON, "json", false, "emit JSON report")
	fs.StringVar(&htmlPath, "html", "", "also write an HTML report to PATH")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "unexpected argument %q\n", fs.Arg(0))
		return 2
	}
	r := Run(o)
	if asJSON {
		if err := WriteJSON(stdout, r); err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 2
		}
	} else {
		WriteText(stdout, r)
	}
	if htmlPath != "" {
		f, err := os.Create(htmlPath)
		if err == nil {
			err = WriteHTML(f, r)
			if cerr := f.Close(); err == nil {
				err = cerr
			}
		}
		if err != nil {
			fmt.Fprintln(stderr, "error writing html:", err)
			return 2
		}
	}
	return r.Exit
}
