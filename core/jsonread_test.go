package core

import (
	"strings"
	"testing"
)

// How the JSON reader treats input that encoding/json used to accept or reject.

const tinySchema = `{"tessera": 1, "name": "t", "version": 1,
  "root": {"slots": {"content": {"allow": {"note": {}}}}},
  "blocks": {"note": {"props": {"text": {"type": "string"}}}}}`

func TestReaderRejects(t *testing.T) {
	cases := map[string]struct{ schema, want string }{
		"unknown field":         {`{"tessera": 1, "nmae": "t"}`, `/nmae: unknown field "nmae"`},
		"field in another case": {`{"Tessera": 1}`, `unknown field "Tessera"`},
		"the same name twice":   {`{"name": "a", "name": "b"}`, `duplicate object member name "name"`},
		"text after the value":  {tinySchema + ` {}`, `unexpected data after the JSON value`},
		"broken JSON":           {`{"name": `, `unexpected EOF`},
		"a fraction":            {`{"version": 1.5}`, `/version: want a whole number, got 1.5`},
		"a string for a number": {`{"version": "1"}`, `/version: want a whole number, got a string`},
		"a number too big":      {`{"version": 1e400}`, `/version:`},
		"a list for an object":  {`{"blocks": []}`, `/blocks: want an object, got a list`},
		"deep unknown field":    {`{"blocks": {"note": {"props": {"text": {"type": "string", "maxLen": 3}}}}}`, `/blocks/note/props/text/maxLen: unknown field`},
	}
	for name, c := range cases {
		_, err := ParseSchema([]byte(c.schema))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got error %v, want one with %q", name, err, c.want)
		}
	}
}

func TestReaderAccepts(t *testing.T) {
	cases := map[string]string{
		"null leaves a field empty": `{"tessera": 1, "name": "t", "version": 1, "limits": null, "migrations": null,
		  "root": {"label": null, "slots": {"content": {"max": null, "allow": {"note": {}}}}},
		  "blocks": {"note": {"props": {"text": {"type": "string", "maxLength": null}}}}}`,
		"a whole number with a point": strings.Replace(tinySchema, `"version": 1`, `"version": 1.0`, 1),
		"whitespace after the value":  tinySchema + "\n\t ",
	}
	for name, schema := range cases {
		if _, err := ParseSchema([]byte(schema)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestPageValuesKeepTheirTypes(t *testing.T) {
	s, err := ParseSchema([]byte(tinySchema))
	if err != nil {
		t.Fatal(err)
	}
	page := `{"tessera": 1, "schema": "t", "schemaVersion": 1, "root": {"slots": {"content": [
	  {"id": "a1", "type": "note", "props": {"text": 5}}]}}}`
	issues := s.Validate([]byte(page))
	if len(issues) != 1 || issues[0].Code != "invalid_type" {
		t.Fatalf("a number for a string prop: got %+v", issues)
	}
}

func TestWritePageEscapesForHTML(t *testing.T) {
	p := &Page{Tessera: 1, Schema: "t", SchemaVersion: 1, Root: Node{Slots: map[string][]Node{
		"content": {{ID: "a1", Type: "note", Props: map[string]any{"text": "</script><b>&", "n": 2.0, "ok": true, "none": nil}}},
	}}}
	out, err := writePage(p)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"tessera":1,"schema":"t","schemaVersion":1,"root":{"slots":{"content":[{"id":"a1","type":"note","props":{"n":2,"none":null,"ok":true,"text":"\u003c/script\u003e\u003cb\u003e\u0026"}}]}}}`
	if string(out) != want {
		t.Fatalf("got\n%s\nwant\n%s", out, want)
	}
}
