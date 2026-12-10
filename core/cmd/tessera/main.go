// Command tessera checks a page against a schema, for servers in any language.
//
//	tessera validate --schema schema.json [page.json]
//
// The page is read from the file, or from standard input when no file is given.
// The issues are printed as a JSON array. Exit status: 0 the page is valid,
// 1 the page has issues, 2 the command, the schema or a file is wrong.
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

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "validate" {
		fmt.Fprintln(stderr, "usage: tessera validate --schema schema.json [page.json]")
		return 2
	}
	flags := flag.NewFlagSet("validate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	schemaPath := flags.String("schema", "", "path to the schema JSON")
	if err := flags.Parse(args[1:]); err != nil {
		return 2
	}
	if *schemaPath == "" || flags.NArg() > 1 {
		fmt.Fprintln(stderr, "usage: tessera validate --schema schema.json [page.json]")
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

	issues := schema.Validate(page)
	if issues == nil {
		issues = []core.Issue{}
	}
	out, _ := json.Marshal(issues)
	fmt.Fprintln(stdout, string(out))
	if len(issues) > 0 {
		return 1
	}
	return 0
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
