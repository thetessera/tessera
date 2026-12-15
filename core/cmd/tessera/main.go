// Command tessera checks pages against a schema, for servers in any language.
//
//	tessera validate --schema schema.json [page.json]
//	tessera migrate  --schema schema.json [page.json]
//
// The page is read from the file, or from standard input when no file is given.
// validate prints the issues as a JSON array. migrate brings an older page up
// to the schema's version and prints {"page": ..., "issues": [...]}; page is
// null when it cannot be migrated. Exit status: 0 the page is valid, 1 the page
// has issues, 2 the command, the schema or a file is wrong.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/thetessera/tessera/core"
)

// maxInput caps what is read, so a huge upload cannot eat the server's memory.
const maxInput = 16 << 20

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

const usage = `usage: tessera validate --schema schema.json [page.json]
       tessera migrate  --schema schema.json [page.json]`

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 || (args[0] != "validate" && args[0] != "migrate") {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(stderr)
	schemaPath := flags.String("schema", "", "path to the schema JSON")
	if err := flags.Parse(args[1:]); err != nil {
		return 2
	}
	if *schemaPath == "" || flags.NArg() > 1 {
		fmt.Fprintln(stderr, usage)
		return 2
	}

	schemaData, err := readFile(*schemaPath)
	if err != nil {
		fmt.Fprintln(stderr, "tessera:", err)
		return 2
	}
	schema, err := core.ParseSchema(schemaData)
	if err != nil {
		fmt.Fprintln(stderr, "tessera: schema:", err)
		return 2
	}

	var page []byte
	if flags.NArg() == 1 {
		page, err = readFile(flags.Arg(0))
	} else {
		page, err = readAll(stdin)
	}
	if err != nil {
		fmt.Fprintln(stderr, "tessera:", err)
		return 2
	}

	var issues []core.Issue
	var out []byte
	if args[0] == "migrate" {
		var migrated []byte
		migrated, issues = schema.Migrate(page)
		out, _ = json.Marshal(struct {
			Page   json.RawMessage `json:"page"`
			Issues []core.Issue    `json:"issues"`
		}{orNull(migrated), orEmpty(issues)})
	} else {
		issues = schema.Validate(page)
		out, _ = json.Marshal(orEmpty(issues))
	}
	fmt.Fprintln(stdout, string(out))
	if len(issues) > 0 {
		return 1
	}
	return 0
}

func orEmpty(issues []core.Issue) []core.Issue {
	if issues == nil {
		return []core.Issue{}
	}
	return issues
}

func orNull(page []byte) json.RawMessage {
	if page == nil {
		return json.RawMessage("null")
	}
	return page
}

func readFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readAll(f)
}

func readAll(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxInput+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxInput {
		return nil, fmt.Errorf("input is larger than %d bytes", maxInput)
	}
	return data, nil
}
