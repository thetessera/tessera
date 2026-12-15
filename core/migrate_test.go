package core

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// Version 3 of a small schema. Version 1 had a "hero" block with "title" and
// "subtitle", and an "ad" block; version 2 renamed hero to header and its
// title to name, dropped subtitle and ads; version 3 added a required "size".
const migratingSchema = `{
  "tessera": 1, "name": "t", "version": 3,
  "root": {"slots": {"content": {"allow": {"header": {}, "box": {}}}}},
  "blocks": {
    "header": {"props": {
      "name": {"type": "string", "required": true},
      "size": {"type": "enum", "options": ["s", "l"], "required": true}
    }},
    "box": {"slots": {"inner": {"allow": {"header": {}}}}}
  },
  "migrations": [
    {"from": 1, "steps": [
      {"op": "renameBlock", "block": "hero", "to": "header"},
      {"op": "renameProp", "block": "header", "from": "title", "to": "name"},
      {"op": "removeProp", "block": "header", "prop": "subtitle"},
      {"op": "removeBlock", "block": "ad"}
    ]},
    {"from": 2, "steps": [
      {"op": "setDefault", "block": "header", "prop": "size", "value": "s"}
    ]}
  ]
}`

const pageV1 = `{"tessera": 1, "schema": "t", "schemaVersion": 1, "root": {"slots": {"content": [
  {"id": "a1", "type": "hero", "props": {"title": "Hi", "subtitle": "old"}},
  {"id": "a2", "type": "ad", "props": {"text": "buy"}},
  {"id": "a3", "type": "box", "slots": {"inner": [
    {"id": "a4", "type": "hero", "props": {"title": "Inside"}},
    {"id": "a5", "type": "ad"}
  ]}}
]}}}`

func migratingTestSchema(t *testing.T) *Schema {
	t.Helper()
	s, err := ParseSchema([]byte(migratingSchema))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestMigrateBringsAnOldPageUpToDate(t *testing.T) {
	out, issues := migratingTestSchema(t).Migrate([]byte(pageV1))
	if len(issues) > 0 {
		t.Fatalf("issues: %v", issues)
	}
	var got, want any
	json.Unmarshal(out, &got)
	json.Unmarshal([]byte(`{"tessera": 1, "schema": "t", "schemaVersion": 3, "root": {"slots": {"content": [
	  {"id": "a1", "type": "header", "props": {"name": "Hi", "size": "s"}},
	  {"id": "a3", "type": "box", "slots": {"inner": [
	    {"id": "a4", "type": "header", "props": {"name": "Inside", "size": "s"}}
	  ]}}
	]}}}`), &want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %s", out)
	}
}

func TestSetDefaultKeepsAnExistingValue(t *testing.T) {
	page := `{"tessera":1,"schema":"t","schemaVersion":2,"root":{"slots":{"content":[
	  {"id":"a1","type":"header","props":{"name":"Hi","size":"l"}}]}}}`
	out, issues := migratingTestSchema(t).Migrate([]byte(page))
	if len(issues) > 0 || !strings.Contains(string(out), `"size":"l"`) {
		t.Fatalf("got %s %v", out, issues)
	}
}

func TestMigrateLeavesACurrentPageAsItIs(t *testing.T) {
	page := `{"tessera":1,"schema":"t","schemaVersion":3,"root":{"slots":{"content":[]}}}`
	out, issues := migratingTestSchema(t).Migrate([]byte(page))
	if string(out) != page || len(issues) > 0 {
		t.Fatalf("got %s %v", out, issues)
	}
}

func TestMigratedPageIsChecked(t *testing.T) {
	// The migrations do not fill "name", so a hero without a title stays invalid.
	page := `{"tessera":1,"schema":"t","schemaVersion":1,"root":{"slots":{"content":[
	  {"id":"a1","type":"hero"}]}}}`
	out, issues := migratingTestSchema(t).Migrate([]byte(page))
	if out == nil || len(issues) != 1 || issues[0].Code != "missing_prop" {
		t.Fatalf("got %s %v", out, issues)
	}
}

func TestPagesThatCannotBeMigrated(t *testing.T) {
	cases := map[string]string{
		"{": "invalid_json",
		`{"tessera":1,"schema":"other","schemaVersion":1}`: "schema_mismatch",
		`{"tessera":1,"schema":"t","schemaVersion":4}`:     "schema_mismatch",
		`{"tessera":1,"schema":"t","schemaVersion":0}`:     "schema_mismatch",
	}
	for page, code := range cases {
		out, issues := migratingTestSchema(t).Migrate([]byte(page))
		if out != nil || len(issues) != 1 || issues[0].Code != code {
			t.Errorf("%s: got %s %v, want %s", page, out, issues, code)
		}
	}
}

func TestAMissingMigrationIsAnIssue(t *testing.T) {
	s, err := ParseSchema([]byte(`{"tessera":1,"name":"t","version":2,"root":{},
	  "migrations":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	_, issues := s.Migrate([]byte(`{"tessera":1,"schema":"t","schemaVersion":1,"root":{}}`))
	if len(issues) != 1 || issues[0].Code != "no_migration" {
		t.Fatalf("got %v", issues)
	}
}

func TestBrokenMigrationsAreSchemaErrors(t *testing.T) {
	cases := map[string]string{
		`{"from":0,"steps":[]}`:                                           "must be from 1 to 2",
		`{"from":3,"steps":[]}`:                                           "must be from 1 to 2",
		`{"from":1,"steps":[]},{"from":1,"steps":[]}`:                     "already has a migration",
		`{"from":1,"steps":[{"op":"explode","block":"x"}]}`:               "unknown operation",
		`{"from":1,"steps":[{"op":"removeProp"}]}`:                        "block: is required",
		`{"from":1,"steps":[{"op":"renameProp","block":"x","from":"a"}]}`: "to: is required",
		`{"from":1,"steps":[{"op":"setDefault","block":"x","prop":"a"}]}`: "value: is required",
		`{"from":1,"steps":[{"op":"renameBlock","block":"x","too":"y"}]}`: "unknown field",
	}
	for migrations, want := range cases {
		_, err := ParseSchema([]byte(`{"tessera":1,"name":"t","version":3,"root":{},"migrations":[` + migrations + `]}`))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", migrations, err, want)
		}
	}
}
