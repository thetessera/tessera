//go:build js && wasm

package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/thetessera/tessera/core"
)

type result struct {
	Error  string       `json:"error,omitempty"`
	Issues []core.Issue `json:"issues"`
}

// migrated is what tesseraMigrate answers: the page is null when it cannot be migrated.
type migrated struct {
	Error  string          `json:"error,omitempty"`
	Page   json.RawMessage `json:"page"`
	Issues []core.Issue    `json:"issues"`
}

func reply(r result) any {
	if r.Issues == nil {
		r.Issues = []core.Issue{}
	}
	out, _ := json.Marshal(r)
	return string(out)
}

func validate(this js.Value, args []js.Value) any {
	if len(args) != 2 {
		return reply(result{Error: "expected two arguments: schema and page"})
	}
	schema, err := core.ParseSchema([]byte(args[0].String()))
	if err != nil {
		return reply(result{Error: err.Error()})
	}
	issues := schema.Validate([]byte(args[1].String()))
	return reply(result{Issues: issues})
}

func migrate(this js.Value, args []js.Value) any {
	answer := migrated{Page: json.RawMessage("null"), Issues: []core.Issue{}}
	if len(args) != 2 {
		answer.Error = "expected two arguments: schema and page"
	} else if schema, err := core.ParseSchema([]byte(args[0].String())); err != nil {
		answer.Error = err.Error()
	} else {
		page, issues := schema.Migrate([]byte(args[1].String()))
		if page != nil {
			answer.Page = page
		}
		if issues != nil {
			answer.Issues = issues
		}
	}
	out, _ := json.Marshal(answer)
	return string(out)
}

func main() {
	js.Global().Set("tesseraValidate", js.FuncOf(validate))
	js.Global().Set("tesseraMigrate", js.FuncOf(migrate))
	select {}
}
