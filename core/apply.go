package core

import "fmt"

// Operations are changes to a page, written as data, the same as in
// packages/core/src/operations.ts. The editor, AI and undo speak this one
// language. An operation only changes the page's shape; whether the result
// is allowed is the validator's job. The cases in testdata/operations.json
// run in both languages, so the two cannot drift apart.

// SlotRef names a list of blocks: a slot of the page root, or of a block.
type SlotRef struct {
	Parent string // the block's id; "" means the page root
	Slot   string
}

type Operation struct {
	Op    string         // "insert", "remove", "move" or "update"
	ID    string         // remove, move, update: the block it changes
	To    SlotRef        // insert, move: where the block goes
	Index int            // insert, move: the position there; move counts after taking the block out
	Block *Node          // insert: the new block
	Props map[string]any // update: props to set; a nil value removes the prop
}

// OperationError means the operation does not fit the page:
// an id that is not there, a position out of range.
type OperationError struct {
	Message string
}

func (e *OperationError) Error() string { return e.Message }

// Apply returns a new page with the operation applied. p is not changed.
func Apply(p *Page, op Operation) (*Page, error) {
	return nil, &OperationError{"not implemented"}
}

// needs lists the fields each operation must have.
var needs = map[string][]string{
	"insert": {"to", "index", "block"},
	"remove": {"id"},
	"move":   {"id", "to", "index"},
	"update": {"id", "props"},
}

func readOperation(r *reader) (op Operation, err error) {
	seen := map[string]bool{}
	err = r.object(func(name string) (err error) {
		seen[name] = true
		switch name {
		case "op":
			op.Op, err = r.str()
		case "id":
			op.ID, err = r.str()
		case "to":
			op.To, err = readSlotRef(r)
		case "index":
			op.Index, err = r.integer()
		case "block":
			var block Node
			block, err = readNode(r)
			op.Block = &block
		case "props":
			// Keeps a null as a nil entry: that is how update removes a prop.
			op.Props, err = readMap(r, (*reader).value)
		default:
			err = r.unknown(name)
		}
		return err
	})
	if err != nil {
		return op, err
	}
	fields, known := needs[op.Op]
	if !known {
		return op, fmt.Errorf("unknown operation %q", op.Op)
	}
	for _, field := range fields {
		if !seen[field] {
			return op, fmt.Errorf("%s needs %s", op.Op, field)
		}
	}
	return op, nil
}

func readSlotRef(r *reader) (ref SlotRef, err error) {
	seen := false
	err = r.object(func(name string) (err error) {
		switch name {
		case "parent":
			ref.Parent, err = r.str()
		case "slot":
			ref.Slot, err = r.str()
			seen = true
		default:
			err = r.unknown(name)
		}
		return err
	})
	if err == nil && !seen {
		err = r.fail("to needs slot")
	}
	return ref, err
}
