package core

import (
	"os"
	"testing"
)

func TestParsePageExample(t *testing.T) {
	data, err := os.ReadFile("../examples/profile/page.json")
	if err != nil {
		t.Fatalf("failed to read page: %s", err)
	}
	p, err := parsePage(data)
	if err != nil {
		t.Fatalf("failed to parse page: %s", err)
	}
	if p.SchemaVersion != 1 {
		t.Errorf("schemaVersion: got %d, want 1", p.SchemaVersion)
	}
	content := p.Root.Slots["content"]
	if len(content) != 3 {
		t.Fatalf("content blocks: got %d, want 3", len(content))
	}
	if content[0].Type != "header" {
		t.Fatalf("first block: got %q, want header", content[0].Type)
	}
}
