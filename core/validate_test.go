package core

import (
	"os"
	"strings"
	"testing"
)

func loadExampleSchema(t *testing.T) *Schema {
	t.Helper()
	data, err := os.ReadFile("../examples/profile/schema.json")
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	s, err := ParseSchema(data)
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	return s
}

func TestValidateExample(t *testing.T) {
	s := loadExampleSchema(t)
	data, err := os.ReadFile("../examples/profile/page.json")
	if err != nil {
		t.Fatalf("read page: %v", err)
	}
	issues := s.Validate(data)
	if len(issues) != 0 {
		t.Fatalf("unexpected issues: %+v", issues)
	}
}

func TestValidateSchemaMismatch(t *testing.T) {
	s := loadExampleSchema(t)
	page := `{"tessera":1,"schema":"landing","schemaVersion":1,"root":{}}`
	issues := s.Validate([]byte(page))
	if len(issues) != 1 {
		t.Fatalf("unexpected issues: %+v", issues)
	}
	if issues[0].Code != "schema_mismatch" {
		t.Errorf("unexpected code: %s", issues[0].Code)
	}
}

func TestValidateUnknownBlock(t *testing.T) {
	s := loadExampleSchema(t)
	data, err := os.ReadFile("../examples/profile/invalid/unknown-block.json")
	if err != nil {
		t.Fatalf("read page: %v", err)
	}
	issues := s.Validate(data)
	if len(issues) != 1 {
		t.Fatalf("unexpected issues: %+v", issues)
	}
	if issues[0].Code != "unknown_block" {
		t.Errorf("unexpected code: %s", issues[0].Code)
	}
	if issues[0].Path != "root.slots.content[1]" {
		t.Errorf("unexpected path: %s", issues[0].Path)
	}
}

func TestValidateBlockNotAllowed(t *testing.T) {
	s := loadExampleSchema(t)
	data, err := os.ReadFile("../examples/profile/invalid/nested-columns.json")
	if err != nil {
		t.Fatalf("read page: %v", err)
	}
	issues := s.Validate(data)
	if len(issues) != 1 {
		t.Fatalf("unexpected issues: %+v", issues)
	}
	if issues[0].Code != "block_not_allowed" {
		t.Errorf("unexpected code: %s", issues[0].Code)
	}
	if issues[0].Path != "root.slots.content[1].slots.left[0]" {
		t.Errorf("unexpected path: %s", issues[0].Path)
	}
}

// want is one expected issue: its code and where it points.
type want struct{ code, path string }

func checkIssues(t *testing.T, got []Issue, wants []want) {
	t.Helper()
	if len(got) != len(wants) {
		t.Fatalf("got %d issues, want %d: %+v", len(got), len(wants), got)
	}
	for i, w := range wants {
		if got[i].Code != w.code || got[i].Path != w.path {
			t.Errorf("issue %d: got %s at %q, want %s at %q",
				i, got[i].Code, got[i].Path, w.code, w.path)
		}
	}
}

// Pages from examples/profile/invalid: each has one thing wrong.
func TestValidateInvalidExamples(t *testing.T) {
	cases := map[string][]want{
		"duplicate-header": {
			{"block_not_first", "root.slots.content[1]"},
			{"too_many_blocks", "root.slots.content"},
		},
		"header-not-first": {{"block_not_first", "root.slots.content[1]"}},
		"duplicate-id":     {{"duplicate_id", "root.slots.content[2]"}},

		"unknown-prop":          {{"unknown_prop", "root.slots.content[0].props.style"}},
		"missing-required-prop": {{"missing_prop", "root.slots.content[0].props.name"}},
		"string-too-long":       {{"string_too_long", "root.slots.content[0].props.name"}},
		"javascript-url":        {{"url_protocol_not_allowed", "root.slots.content[1].props.items[0].href"}},
		"image-host-not-allowed": {
			{"url_host_not_allowed", "root.slots.content[0].props.avatar.src"},
		},
	}

	s := loadExampleSchema(t)
	for name, wants := range cases {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile("../examples/profile/invalid/" + name + ".json")
			if err != nil {
				t.Fatalf("read page: %v", err)
			}
			checkIssues(t, s.Validate(data), wants)
		})
	}
}

// Structure problems that have no example file, on a tiny schema:
// a "box" holds up to two "box" or "note" blocks in its "items" slot.
func TestValidateStructure(t *testing.T) {
	s, err := ParseSchema([]byte(`{"tessera":1,"name":"t","version":1,
		"limits":{"maxBlocks":4,"maxDepth":2},
		"root":{"slots":{"main":{"min":1,"allow":{"box":{},"note":{"min":1}}}}},
		"blocks":{
			"box":{"slots":{"items":{"max":2,"allow":{"box":{},"note":{}}}}},
			"note":{}
		}}`))
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	page := func(main string) []byte {
		return []byte(`{"tessera":1,"schema":"t","schemaVersion":1,"root":{"slots":{"main":[` + main + `]}}}`)
	}
	note := func(id string) string { return `{"id":"` + id + `","type":"note"}` }

	cases := map[string]struct {
		page  []byte
		wants []want
	}{
		"valid": {page(note("a")), nil},
		"empty slot": {page(""), []want{
			{"too_few_blocks", "root.slots.main"}, // the slot itself
			{"too_few_blocks", "root.slots.main"}, // "note" in it
		}},
		"too many in slot": {
			page(note("a") + `,{"id":"b","type":"box","slots":{"items":[` +
				note("c") + `,` + note("d") + `,` + note("e") + `]}}`),
			[]want{
				{"too_many_blocks", "root.slots.main[1].slots.items"},
				{"too_many_blocks_total", "root"},
			},
		},
		"too many on page": {
			page(note("a") + `,` + note("b") + `,` + note("c") + `,` + note("d") + `,` + note("e")),
			[]want{{"too_many_blocks_total", "root"}},
		},
		"too deep": {
			page(note("a") + `,{"id":"b","type":"box","slots":{"items":[` +
				`{"id":"c","type":"box","slots":{"items":[` + note("d") + `]}}]}}`),
			[]want{{"too_deep", "root.slots.main[1].slots.items[0].slots.items[0]"}},
		},
		"unknown slot": {
			page(`{"id":"a","type":"note","slots":{"extra":[]}}`),
			[]want{{"unknown_slot", "root.slots.main[0].slots.extra"}},
		},
		"empty id":     {page(note("")), []want{{"invalid_id", "root.slots.main[0]"}}},
		"bad id":       {page(note("a b")), []want{{"invalid_id", "root.slots.main[0]"}}},
		"id not latin": {page(note("имя")), []want{{"invalid_id", "root.slots.main[0]"}}},
		"id too long":  {page(note(strings.Repeat("a", 65))), []want{{"invalid_id", "root.slots.main[0]"}}},
		"id of 64":     {page(note(strings.Repeat("a", 64))), nil},
		"id all kinds": {page(note("aZ09_-")), nil},
		"unknown key":  {page(`{"id":"a","type":"note","style":"x"}`), []want{{"invalid_json", ""}}},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			checkIssues(t, s.Validate(c.page), c.wants)
		})
	}
}
