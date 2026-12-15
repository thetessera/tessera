package core

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"
)

type Page struct {
	Tessera       int    `json:"tessera"`
	Schema        string `json:"schema"`
	SchemaVersion int    `json:"schemaVersion"`
	Root          Node   `json:"root"`
}

type Node struct {
	ID    string            `json:"id,omitempty"`
	Type  string            `json:"type,omitempty"`
	Props map[string]any    `json:"props,omitempty"`
	Slots map[string][]Node `json:"slots,omitempty"`
}

func parsePage(data []byte) (*Page, error) {
	r := newReader(data)
	p, err := readPage(r)
	if err == nil {
		err = r.end()
	}
	if err != nil {
		return nil, fmt.Errorf("parse page: %w", err)
	}
	return &p, nil
}

func readPage(r *reader) (p Page, err error) {
	err = r.object(func(name string) (err error) {
		switch name {
		case "tessera":
			p.Tessera, err = r.integer()
		case "schema":
			p.Schema, err = r.str()
		case "schemaVersion":
			p.SchemaVersion, err = r.integer()
		case "root":
			p.Root, err = readNode(r)
		default:
			err = r.unknown(name)
		}
		return err
	})
	return p, err
}

func readNode(r *reader) (n Node, err error) {
	err = r.object(func(name string) (err error) {
		switch name {
		case "id":
			n.ID, err = r.str()
		case "type":
			n.Type, err = r.str()
		case "props":
			n.Props, err = readMap(r, (*reader).value)
		case "slots":
			n.Slots, err = readMap(r, func(r *reader) ([]Node, error) { return readList(r, readNode) })
		default:
			err = r.unknown(name)
		}
		return err
	})
	return n, err
}

// writePage writes a page as JSON the way encoding/json did: fields in the
// order of the struct, empty ones of Node left out, object keys sorted, and
// <, >, & and the JavaScript line separators escaped so the JSON is safe
// to put inside a <script> element.
func writePage(p *Page) ([]byte, error) {
	var buf bytes.Buffer
	e := jsontext.NewEncoder(&buf, jsontext.EscapeForHTML(true), jsontext.EscapeForJS(true))
	w := &writer{e: e}
	w.token(jsontext.BeginObject)
	w.field("tessera", jsontext.Int(int64(p.Tessera)))
	w.field("schema", jsontext.String(p.Schema))
	w.field("schemaVersion", jsontext.Int(int64(p.SchemaVersion)))
	w.token(jsontext.String("root"))
	w.node(p.Root)
	w.token(jsontext.EndObject)
	if w.err != nil {
		return nil, w.err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// writer remembers the first error, so writing code does not check every call.
type writer struct {
	e   *jsontext.Encoder
	err error
}

func (w *writer) token(t jsontext.Token) {
	if w.err == nil {
		w.err = w.e.WriteToken(t)
	}
}

func (w *writer) field(name string, value jsontext.Token) {
	w.token(jsontext.String(name))
	w.token(value)
}

func (w *writer) node(n Node) {
	w.token(jsontext.BeginObject)
	if n.ID != "" {
		w.field("id", jsontext.String(n.ID))
	}
	if n.Type != "" {
		w.field("type", jsontext.String(n.Type))
	}
	if len(n.Props) > 0 {
		w.token(jsontext.String("props"))
		w.value(n.Props)
	}
	if len(n.Slots) > 0 {
		w.token(jsontext.String("slots"))
		w.token(jsontext.BeginObject)
		for _, name := range sortedKeys(n.Slots) {
			w.token(jsontext.String(name))
			w.token(jsontext.BeginArray)
			for _, child := range n.Slots[name] {
				w.node(child)
			}
			w.token(jsontext.EndArray)
		}
		w.token(jsontext.EndObject)
	}
	w.token(jsontext.EndObject)
}

// value writes what reader.value reads.
func (w *writer) value(v any) {
	switch v := v.(type) {
	case nil:
		w.token(jsontext.Null)
	case bool:
		w.token(jsontext.Bool(v))
	case float64:
		w.token(jsontext.Float(v))
	case string:
		w.token(jsontext.String(v))
	case []any:
		w.token(jsontext.BeginArray)
		for _, item := range v {
			w.value(item)
		}
		w.token(jsontext.EndArray)
	case map[string]any:
		w.token(jsontext.BeginObject)
		for _, key := range sortedKeys(v) {
			w.token(jsontext.String(key))
			w.value(v[key])
		}
		w.token(jsontext.EndObject)
	default:
		if w.err == nil {
			w.err = fmt.Errorf("cannot write %T as JSON", v)
		}
	}
}
