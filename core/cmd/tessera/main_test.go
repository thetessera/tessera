package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

const (
	schema = "../../../examples/profile/schema.json"
	page   = "../../../examples/profile/page.json"
)

func call(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestValidPageFromFile(t *testing.T) {
	code, out, _ := call(t, "", "validate", "--schema", schema, page)
	if code != 0 || out != "[]\n" {
		t.Fatalf("got %d %q", code, out)
	}
}

func TestPageWithIssuesFromStdin(t *testing.T) {
	bad, err := os.ReadFile("../../../examples/profile/invalid/javascript-url.json")
	if err != nil {
		t.Fatal(err)
	}
	code, out, _ := call(t, string(bad), "validate", "--schema", schema)
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	var issues []map[string]string
	if err := json.Unmarshal([]byte(out), &issues); err != nil || len(issues) == 0 {
		t.Fatalf("bad output %q: %v", out, err)
	}
	if issues[0]["code"] == "" || issues[0]["path"] == "" {
		t.Fatalf("issue without code or path: %v", issues[0])
	}
}

func TestBrokenJSONIsAnIssue(t *testing.T) {
	code, _, _ := call(t, "{", "validate", "--schema", schema)
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
}

func TestUsageAndSchemaErrors(t *testing.T) {
	cases := [][]string{
		{},
		{"check"},
		{"validate"},
		{"validate", "--schema", "missing.json"},
		{"validate", "--schema", page},
		{"validate", "--schema", schema, "a.json", "b.json"},
	}
	for _, args := range cases {
		code, out, errOut := call(t, "{}", args...)
		if code != 2 || out != "" || errOut == "" {
			t.Errorf("%v: got %d %q %q", args, code, out, errOut)
		}
	}
}

func TestMigrateACurrentPage(t *testing.T) {
	code, out, _ := call(t, "", "migrate", "--schema", schema, page)
	var result struct {
		Page   map[string]any
		Issues []map[string]string
	}
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("bad output %q: %v", out, err)
	}
	if code != 0 || result.Page["schema"] != "profile" || len(result.Issues) != 0 {
		t.Fatalf("got %d %q", code, out)
	}
}

func TestMigrateAPageThatCannotBe(t *testing.T) {
	code, out, _ := call(t, `{"tessera":1,"schema":"other","schemaVersion":1}`, "migrate", "--schema", schema)
	if code != 1 || !strings.HasPrefix(out, `{"page":null,"issues":[{`) {
		t.Fatalf("got %d %q", code, out)
	}
}
