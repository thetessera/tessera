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

func main() {
	js.Global().Set("tesseraValidate", js.FuncOf(validate))
	select {}
}
