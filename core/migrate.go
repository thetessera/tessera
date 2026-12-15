package core

import (
	"fmt"
)

// Migration turns a page of version From into version From+1.
type Migration struct {
	From  int    `json:"from"`
	Steps []Step `json:"steps"`
}

// Step is one change applied to every block of type Block:
//
//	renameProp   From -> To; a value already under To is replaced
//	removeProp   Prop
//	setDefault   Prop = Value, only where Prop is missing
//	renameBlock  the type becomes To
//	removeBlock  the block goes, with the blocks inside it
type Step struct {
	Op    string `json:"op"`
	Block string `json:"block"`
	Prop  string `json:"prop,omitempty"`
	From  string `json:"from,omitempty"`
	To    string `json:"to,omitempty"`
	Value any    `json:"value,omitempty"`

	// HasValue tells "value": null, a valid default, from no value at all.
	HasValue bool `json:"-"`
}

func readMigration(r *reader) (m Migration, err error) {
	err = r.object(func(name string) (err error) {
		switch name {
		case "from":
			m.From, err = r.integer()
		case "steps":
			m.Steps, err = readList(r, readStep)
		default:
			err = r.unknown(name)
		}
		return err
	})
	return m, err
}

func readStep(r *reader) (st Step, err error) {
	err = r.object(func(name string) (err error) {
		switch name {
		case "op":
			st.Op, err = r.str()
		case "block":
			st.Block, err = r.str()
		case "prop":
			st.Prop, err = r.str()
		case "from":
			st.From, err = r.str()
		case "to":
			st.To, err = r.str()
		case "value":
			st.Value, err = r.value()
			st.HasValue = true
		default:
			err = r.unknown(name)
		}
		return err
	})
	return st, err
}

func (s *Schema) checkMigrations() error {
	seen := map[int]bool{}
	for i, m := range s.Migrations {
		path := fmt.Sprintf("migrations[%d]", i)
		if m.From < 1 || m.From >= s.Version {
			return fmt.Errorf("%s.from: must be from 1 to %d, got %d", path, s.Version-1, m.From)
		}
		if seen[m.From] {
			return fmt.Errorf("%s.from: version %d already has a migration", path, m.From)
		}
		seen[m.From] = true
		for j, step := range m.Steps {
			if err := step.check(); err != nil {
				return fmt.Errorf("%s.steps[%d]: %w", path, j, err)
			}
		}
	}
	return nil
}

func (st Step) check() error {
	if st.Block == "" {
		return fmt.Errorf("block: is required")
	}
	need := func(name, value string) error {
		if value == "" {
			return fmt.Errorf("%s: is required for %s", name, st.Op)
		}
		return nil
	}
	switch st.Op {
	case "renameProp":
		if err := need("from", st.From); err != nil {
			return err
		}
		return need("to", st.To)
	case "removeProp":
		return need("prop", st.Prop)
	case "setDefault":
		if !st.HasValue {
			return fmt.Errorf("value: is required for setDefault")
		}
		return need("prop", st.Prop)
	case "renameBlock":
		return need("to", st.To)
	case "removeBlock":
		return nil
	default:
		return fmt.Errorf("op: unknown operation %q", st.Op)
	}
}

// Migrate brings a page up to the schema's version and checks the result.
// It returns the page and its issues: no issues means the page is valid.
// When the page cannot be migrated, the page is nil and the issues say why.
// A page already at the schema's version comes back unchanged.
func (s *Schema) Migrate(data []byte) ([]byte, []Issue) {
	p, err := parsePage(data)
	if err != nil {
		return nil, []Issue{{Code: "invalid_json", Message: err.Error()}}
	}
	if p.Schema != s.Name || p.SchemaVersion < 1 || p.SchemaVersion > s.Version {
		return nil, []Issue{{
			Path: "schema",
			Code: "schema_mismatch",
			Message: fmt.Sprintf("page is for schema %q version %d, cannot migrate to %q version %d",
				p.Schema, p.SchemaVersion, s.Name, s.Version),
		}}
	}
	if p.SchemaVersion == s.Version {
		return data, s.Validate(data)
	}

	byFrom := map[int]Migration{}
	for _, m := range s.Migrations {
		byFrom[m.From] = m
	}
	for p.SchemaVersion < s.Version {
		m, ok := byFrom[p.SchemaVersion]
		if !ok {
			return nil, []Issue{{
				Path:    "schemaVersion",
				Code:    "no_migration",
				Message: fmt.Sprintf("the schema has no migration from version %d", p.SchemaVersion),
			}}
		}
		for _, step := range m.Steps {
			p.Root.Slots = applyStep(step, p.Root.Slots)
		}
		p.SchemaVersion++
	}

	out, err := writePage(p)
	if err != nil {
		return nil, []Issue{{Code: "invalid_json", Message: err.Error()}}
	}
	return out, s.Validate(out)
}

// applyStep changes the blocks in the slots and in the slots inside them.
func applyStep(step Step, slots map[string][]Node) map[string][]Node {
	for name, nodes := range slots {
		kept := nodes[:0]
		for _, n := range nodes {
			if n.Type == step.Block {
				if step.Op == "removeBlock" {
					continue
				}
				n = applyToBlock(step, n)
			}
			n.Slots = applyStep(step, n.Slots)
			kept = append(kept, n)
		}
		slots[name] = kept
	}
	return slots
}

func applyToBlock(step Step, n Node) Node {
	switch step.Op {
	case "renameBlock":
		n.Type = step.To
	case "renameProp":
		if v, ok := n.Props[step.From]; ok {
			delete(n.Props, step.From)
			n.Props[step.To] = v
		}
	case "removeProp":
		delete(n.Props, step.Prop)
	case "setDefault":
		if _, ok := n.Props[step.Prop]; !ok {
			if n.Props == nil {
				n.Props = map[string]any{}
			}
			// Shared by every block it is set on: safe, because the migrated
			// page is only written out, never changed in place.
			n.Props[step.Prop] = step.Value
		}
	}
	return n
}
