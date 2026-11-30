package core

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type Page struct {
	Tessera       int    `json:"tessera"`
	Schema        string `json:"schema"`
	SchemaVersion int    `json:"schemaVersion"`
	Root          Node   `json:"root"`
}

type Node struct {
	ID    string            `json:"id"`
	Type  string            `json:"type"`
	Props map[string]any    `json:"props"`
	Slots map[string][]Node `json:"slots"`
}

func parsePage(data []byte) (*Page, error) {
	var p Page
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&p); err != nil {
		return nil, fmt.Errorf("parse page: %w", err)
	}
	return &p, nil
}
