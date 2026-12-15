//go:build js && wasm

package main

import (
	"bytes"
	"encoding/json/jsontext"
	"syscall/js"

	"github.com/thetessera/tessera/core"
)

// answer is what both functions return to JavaScript, as JSON text:
//
//	tesseraValidate  {"error"?: "...", "issues": [...]}
//	tesseraMigrate   {"error"?: "...", "page": {...} or null, "issues": [...]}
//
// It is written with jsontext, not encoding/json: see core/jsonread.go.
type answer struct {
	err      string
	withPage bool   // tesseraMigrate answers with a page
	page     []byte // nil: the page could not be migrated
	issues   []core.Issue
}

func (a answer) String() string {
	var buf bytes.Buffer
	e := jsontext.NewEncoder(&buf)
	var failed error
	token := func(t jsontext.Token) {
		if failed == nil {
			failed = e.WriteToken(t)
		}
	}

	token(jsontext.BeginObject)
	if a.err != "" {
		token(jsontext.String("error"))
		token(jsontext.String(a.err))
	}
	if a.withPage {
		token(jsontext.String("page"))
		if a.page == nil {
			token(jsontext.Null)
		} else if failed == nil {
			failed = e.WriteValue(jsontext.Value(a.page))
		}
	}
	token(jsontext.String("issues"))
	token(jsontext.BeginArray)
	for _, issue := range a.issues {
		token(jsontext.BeginObject)
		token(jsontext.String("path"))
		token(jsontext.String(issue.Path))
		token(jsontext.String("code"))
		token(jsontext.String(issue.Code))
		token(jsontext.String("message"))
		token(jsontext.String(issue.Message))
		token(jsontext.EndObject)
	}
	token(jsontext.EndArray)
	token(jsontext.EndObject)

	if failed != nil {
		return answer{err: "cannot write the answer: " + failed.Error(), withPage: a.withPage}.String()
	}
	return string(bytes.TrimSuffix(buf.Bytes(), []byte("\n")))
}

func validate(this js.Value, args []js.Value) any {
	if len(args) != 2 {
		return answer{err: "expected two arguments: schema and page"}.String()
	}
	schema, err := core.ParseSchema([]byte(args[0].String()))
	if err != nil {
		return answer{err: err.Error()}.String()
	}
	return answer{issues: schema.Validate([]byte(args[1].String()))}.String()
}

func migrate(this js.Value, args []js.Value) any {
	if len(args) != 2 {
		return answer{err: "expected two arguments: schema and page", withPage: true}.String()
	}
	schema, err := core.ParseSchema([]byte(args[0].String()))
	if err != nil {
		return answer{err: err.Error(), withPage: true}.String()
	}
	page, issues := schema.Migrate([]byte(args[1].String()))
	return answer{page: page, withPage: true, issues: issues}.String()
}

func main() {
	js.Global().Set("tesseraValidate", js.FuncOf(validate))
	js.Global().Set("tesseraMigrate", js.FuncOf(migrate))
	select {}
}
