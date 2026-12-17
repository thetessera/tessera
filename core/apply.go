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
	next := *p
	next.Root = cloneNode(p.Root)
	root := &next.Root

	switch op.Op {
	case "insert":
		if op.Block == nil {
			return nil, &OperationError{"insert needs block"}
		}
		if _, found := find(root, op.Block.ID); found {
			return nil, &OperationError{fmt.Sprintf("block %s already exists", op.Block.ID)}
		}
		slots, err := slotList(root, op.To)
		if err != nil {
			return nil, err
		}
		if err := insertAt(slots, op.To.Slot, op.Index, cloneNode(*op.Block)); err != nil {
			return nil, err
		}

	case "remove":
		at, err := located(root, op.ID)
		if err != nil {
			return nil, err
		}
		at.take()

	case "move":
		at, err := located(root, op.ID)
		if err != nil {
			return nil, err
		}
		block := at.take()
		if op.To.Parent != "" {
			if _, inside := find(&block, op.To.Parent); inside || op.To.Parent == block.ID {
				return nil, &OperationError{fmt.Sprintf("block %s cannot move inside itself", block.ID)}
			}
		}
		slots, err := slotList(root, op.To)
		if err != nil {
			return nil, err
		}
		if err := insertAt(slots, op.To.Slot, op.Index, block); err != nil {
			return nil, err
		}

	case "update":
		at, err := located(root, op.ID)
		if err != nil {
			return nil, err
		}
		block := at.node()
		if block.Props == nil {
			block.Props = map[string]any{}
		}
		for name, value := range op.Props {
			if value == nil {
				delete(block.Props, name)
			} else {
				block.Props[name] = cloneValue(value)
			}
		}

	default:
		return nil, &OperationError{fmt.Sprintf("unknown operation %q", op.Op)}
	}
	return &next, nil
}

// location is where a block is: a slot of its parent and its position there.
// The slot is kept as map and name, because a slice inside a map cannot be
// changed in place: changing the list means storing a new one under the name.
type location struct {
	slots map[string][]Node
	slot  string
	index int
}

func (l location) node() *Node {
	return &l.slots[l.slot][l.index]
}

// take removes the block from its slot and returns it.
func (l location) take() Node {
	list := l.slots[l.slot]
	block := list[l.index]
	l.slots[l.slot] = append(list[:l.index:l.index], list[l.index+1:]...)
	return block
}

// find searches every slot of from, at every depth. Slots are searched in
// name order, so a page with a repeated id (invalid anyway) gives the same
// answer every time.
func find(from *Node, id string) (location, bool) {
	for _, name := range sortedKeys(from.Slots) {
		list := from.Slots[name]
		for i := range list {
			if list[i].ID == id {
				return location{from.Slots, name, i}, true
			}
			if inside, found := find(&list[i], id); found {
				return inside, true
			}
		}
	}
	return location{}, false
}

func located(root *Node, id string) (location, error) {
	at, found := find(root, id)
	if !found {
		return at, &OperationError{fmt.Sprintf("no block %s", id)}
	}
	return at, nil
}

// slotList returns the slots that hold ref.Slot, creating the slot (and the
// block's slots) when it is not there yet.
func slotList(root *Node, ref SlotRef) (map[string][]Node, error) {
	owner := root
	if ref.Parent != "" {
		at, err := located(root, ref.Parent)
		if err != nil {
			return nil, err
		}
		owner = at.node()
	}
	if owner.Slots == nil {
		owner.Slots = map[string][]Node{}
	}
	if _, ok := owner.Slots[ref.Slot]; !ok {
		owner.Slots[ref.Slot] = []Node{}
	}
	return owner.Slots, nil
}

func insertAt(slots map[string][]Node, slot string, index int, block Node) error {
	list := slots[slot]
	if index < 0 || index > len(list) {
		return &OperationError{fmt.Sprintf("position %d is outside 0..%d", index, len(list))}
	}
	grown := make([]Node, 0, len(list)+1)
	grown = append(grown, list[:index]...)
	grown = append(grown, block)
	grown = append(grown, list[index:]...)
	slots[slot] = grown
	return nil
}

// cloneNode copies a block down to the last value: Go maps and slices are
// shared, so a shallow copy would let a change of the result reach the page
// passed in. nil Props and Slots stay nil, so writePage leaves them out.
func cloneNode(n Node) Node {
	c := Node{ID: n.ID, Type: n.Type}
	if n.Props != nil {
		c.Props = make(map[string]any, len(n.Props))
		for name, value := range n.Props {
			c.Props[name] = cloneValue(value)
		}
	}
	if n.Slots != nil {
		c.Slots = make(map[string][]Node, len(n.Slots))
		for name, list := range n.Slots {
			copied := make([]Node, len(list))
			for i, child := range list {
				copied[i] = cloneNode(child)
			}
			c.Slots[name] = copied
		}
	}
	return c
}

// cloneValue copies a prop value. Strings, numbers, bools and nil need no copy.
func cloneValue(v any) any {
	switch v := v.(type) {
	case map[string]any:
		c := make(map[string]any, len(v))
		for key, item := range v {
			c[key] = cloneValue(item)
		}
		return c
	case []any:
		c := make([]any, len(v))
		for i, item := range v {
			c[i] = cloneValue(item)
		}
		return c
	}
	return v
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
