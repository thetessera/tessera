package core

import (
	"fmt"
	"sort"
)

// Issue is one problem found in a page.
type Issue struct {
	Path    string `json:"path"`    // where: "root.slots.content[1]"
	Code    string `json:"code"`    // what, for programs: "unknown_block"
	Message string `json:"message"` // what, for people
}

// Validate checks a page against the schema and returns every problem found.
// An empty result means the page is valid.
func (s *Schema) Validate(data []byte) []Issue {
	p, err := parsePage(data)
	if err != nil {
		return []Issue{{
			Code:    "invalid_json",
			Message: err.Error(),
		}}
	}
	if p.Tessera != 1 {
		return []Issue{{
			Path:    "tessera",
			Code:    "unsupported_format",
			Message: fmt.Sprintf("tessera: got %d, want 1", p.Tessera),
		}}
	}
	if p.Schema != s.Name || p.SchemaVersion != s.Version {
		return []Issue{{
			Path: "schema",
			Code: "schema_mismatch",
			Message: fmt.Sprintf("page is for schema %q version %d, want %q version %d",
				p.Schema, p.SchemaVersion, s.Name, s.Version),
		}}
	}

	v := &validator{schema: s, ids: map[string]string{}}
	v.node("root", s.Root, p.Root, 0)
	if max := s.Limits.MaxBlocks; max > 0 && v.blocks > max {
		v.add("root", "too_many_blocks_total",
			fmt.Sprintf("page has %d blocks, at most %d allowed", v.blocks, max))
	}
	return v.issues
}

// validator holds what has to be remembered while walking one page.
type validator struct {
	schema *Schema
	issues []Issue
	ids    map[string]string // block id -> path where it was first seen
	blocks int               // blocks seen so far, on the whole page
}

func (v *validator) add(path, code, message string) {
	v.issues = append(v.issues, Issue{Path: path, Code: code, Message: message})
}

// node checks the props and the slots of one node: the root or a block.
// depth is how deep the node is: 0 for the root, 1 for its blocks.
func (v *validator) node(path string, def Block, node Node, depth int) {
	v.fields(path+".props", def.Props, node.Props)
	for _, slotName := range sortedKeys(node.Slots) {
		if _, ok := def.Slots[slotName]; !ok {
			v.add(path+".slots."+slotName, "unknown_slot",
				fmt.Sprintf("unknown slot %q", slotName))
		}
	}
	for _, slotName := range sortedKeys(def.Slots) {
		v.slot(path+".slots."+slotName, slotName, def.Slots[slotName], node.Slots[slotName], depth+1)
	}
}

// slot checks the blocks of one slot. depth is the depth of those blocks.
func (v *validator) slot(path, name string, def Slot, children []Node, depth int) {
	counts := map[string]int{}
	for i, child := range children {
		childPath := fmt.Sprintf("%s[%d]", path, i)
		counts[child.Type]++
		v.blocks++
		v.id(childPath, child.ID)

		childDef, ok := v.schema.Blocks[child.Type]
		if !ok {
			v.add(childPath, "unknown_block",
				fmt.Sprintf("unknown block type %q", child.Type))
			continue
		}
		rule, ok := def.Allow[child.Type]
		if !ok {
			v.add(childPath, "block_not_allowed",
				fmt.Sprintf("block %q is not allowed in slot %q", child.Type, name))
			continue
		}
		if rule.Position == "first" && i != 0 {
			v.add(childPath, "block_not_first",
				fmt.Sprintf("block %q must be first in slot %q", child.Type, name))
		}
		if max := v.schema.Limits.MaxDepth; max > 0 && depth > max {
			v.add(childPath, "too_deep",
				fmt.Sprintf("block is at depth %d, at most %d allowed", depth, max))
			continue
		}
		v.node(childPath, childDef, child, depth)
	}

	if len(children) < def.Min {
		v.add(path, "too_few_blocks",
			fmt.Sprintf("%d blocks, at least %d required", len(children), def.Min))
	}
	if def.Max != nil && len(children) > *def.Max {
		v.add(path, "too_many_blocks",
			fmt.Sprintf("%d blocks, at most %d allowed", len(children), *def.Max))
	}
	for _, typeName := range sortedKeys(def.Allow) {
		rule, n := def.Allow[typeName], counts[typeName]
		if n < rule.Min {
			v.add(path, "too_few_blocks",
				fmt.Sprintf("%d %q blocks, at least %d required", n, typeName, rule.Min))
		}
		if rule.Max != nil && n > *rule.Max {
			v.add(path, "too_many_blocks",
				fmt.Sprintf("%d %q blocks, at most %d allowed", n, typeName, *rule.Max))
		}
	}
}

// id checks the shape of a block id and that no other block has it.
func (v *validator) id(path, id string) {
	if !validID(id) {
		v.add(path, "invalid_id",
			fmt.Sprintf("id %q must be 1-64 characters of A-Z a-z 0-9 _ -", id))
		return
	}
	if first, ok := v.ids[id]; ok {
		v.add(path, "duplicate_id",
			fmt.Sprintf("id %q is already used by %s", id, first))
		return
	}
	v.ids[id] = path
}

// validID reports whether id is 1-64 characters of A-Z a-z 0-9 _ -.
// It is a plain loop, not a regular expression: the regexp package is large
// and does not run under TinyGo, which builds the browser version.
func validID(id string) bool {
	if len(id) < 1 || len(id) > 64 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		digit := c >= '0' && c <= '9'
		if !letter && !digit && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

// sortedKeys returns the keys of a map in a fixed order, so that the same
// page always gives the same issues in the same order.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
