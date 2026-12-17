package core

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// sharedCase is one case of testdata/operations.json, which the TypeScript tests run too.
type sharedCase struct {
	name      string
	page      Page
	operation Operation
	wantPage  *Page
	wantError string
}

func readSharedCases(t *testing.T) []sharedCase {
	t.Helper()
	data, err := os.ReadFile("testdata/operations.json")
	if err != nil {
		t.Fatal(err)
	}
	r := newReader(data)
	cases, err := readList(r, func(r *reader) (c sharedCase, err error) {
		err = r.object(func(name string) (err error) {
			switch name {
			case "name":
				c.name, err = r.str()
			case "page":
				c.page, err = readPage(r)
			case "operation":
				c.operation, err = readOperation(r)
			case "expect":
				err = r.object(func(name string) (err error) {
					switch name {
					case "page":
						var p Page
						p, err = readPage(r)
						c.wantPage = &p
					case "error":
						c.wantError, err = r.str()
					default:
						err = r.unknown(name)
					}
					return err
				})
			default:
				err = r.unknown(name)
			}
			return err
		})
		return c, err
	})
	if err == nil {
		err = r.end()
	}
	if err != nil {
		t.Fatalf("read testdata/operations.json: %s", err)
	}
	return cases
}

func TestSharedOperationCases(t *testing.T) {
	for _, c := range readSharedCases(t) {
		t.Run(c.name, func(t *testing.T) {
			got, err := Apply(&c.page, c.operation)
			if c.wantError != "" {
				var opErr *OperationError
				if !errors.As(err, &opErr) || opErr.Message != c.wantError {
					t.Fatalf("got error %v, want OperationError %q", err, c.wantError)
				}
				return
			}
			if err != nil {
				t.Fatalf("got error %v", err)
			}
			gotJSON, err := writePage(got)
			if err != nil {
				t.Fatal(err)
			}
			wantJSON, err := writePage(c.wantPage)
			if err != nil {
				t.Fatal(err)
			}
			if string(gotJSON) != string(wantJSON) {
				t.Errorf("got  %s\nwant %s", gotJSON, wantJSON)
			}
		})
	}
}

func TestReadOperationRejects(t *testing.T) {
	tests := []struct{ json, want string }{
		{`{"op":"drop","id":"a"}`, `unknown operation "drop"`},
		{`{"op":"remove"}`, "remove needs id"},
		{`{"op":"insert","to":{"slot":"c"},"index":0}`, "insert needs block"},
		{`{"op":"move","id":"a","to":{"slot":"c"}}`, "move needs index"},
		{`{"op":"update","id":"a"}`, "update needs props"},
		{`{"op":"move","id":"a","to":{"parent":"b"},"index":0}`, "to needs slot"},
		{`{"op":"remove","id":"a","extra":1}`, `unknown field "extra"`},
	}
	for _, tt := range tests {
		_, err := readOperation(newReader([]byte(tt.json)))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: got error %v, want %q", tt.json, err, tt.want)
		}
	}
}

// Go maps are shared, not copied: changing the result must not reach the page passed in.
func TestApplyDoesNotChangeTheInput(t *testing.T) {
	data, err := os.ReadFile("../examples/profile/page.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := parsePage(data)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := writePage(p)

	got, err := Apply(p, Operation{Op: "update", ID: "k7f3m2q9", Props: map[string]any{"name": "Aruzhan B."}})
	if err != nil {
		t.Fatal(err)
	}
	got.Root.Slots["content"][0].Props["avatar"].(map[string]any)["alt"] = "changed in the result"
	if _, err := Apply(p, Operation{Op: "remove", ID: "c4d9t6w3"}); err != nil {
		t.Fatal(err)
	}

	if after, _ := writePage(p); string(after) != string(before) {
		t.Errorf("the page passed in changed:\n%s", after)
	}
}
