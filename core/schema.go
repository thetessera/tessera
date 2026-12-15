package core

import (
	"fmt"
)

// Schema describes which blocks and props a page may contain.
type Schema struct {
	Tessera int              `json:"tessera"`
	Name    string           `json:"name"`
	Version int              `json:"version"`
	Limits  Limits           `json:"limits"`
	Root    Block            `json:"root"`
	Blocks  map[string]Block `json:"blocks"`

	// Migrations bring pages of older versions up to this one.
	Migrations []Migration `json:"migrations"`
}

// Limits caps the size of a whole page.
type Limits struct {
	MaxBlocks int `json:"maxBlocks"`
	MaxDepth  int `json:"maxDepth"`
}

// Block describes one block type: its props and the slots that hold other
// blocks. The page root has the same shape.
type Block struct {
	Label       string          `json:"label"`
	Description string          `json:"description"`
	Props       map[string]Prop `json:"props"`
	Slots       map[string]Slot `json:"slots"`
}

// Slot describes a place inside a block where other blocks can be put.
type Slot struct {
	Min   int                  `json:"min"`
	Max   *int                 `json:"max"`
	Allow map[string]AllowRule `json:"allow"`
}

// AllowRule limits how one block type may be used inside a slot.
type AllowRule struct {
	Min      int    `json:"min"`
	Max      *int   `json:"max"`
	Position string `json:"position"`
}

// Prop describes one field of a block. Which constraints apply depends on Type.
type Prop struct {
	// all types
	Type     string `json:"type"`
	Label    string `json:"label"`
	Required bool   `json:"required"`

	// string, richtext
	MaxLength *int `json:"maxLength"`

	// url
	Protocols []string `json:"protocols"`
	Hosts     []string `json:"hosts"`

	// enum
	Options []string `json:"options"`
	Default string   `json:"default"`

	// object
	Fields map[string]Prop `json:"fields"`

	// list
	Of       *Prop `json:"of"`
	MinItems int   `json:"minItems"`
	MaxItems *int  `json:"maxItems"`

	// richtext
	Nodes []string  `json:"nodes"`
	Marks []string  `json:"marks"`
	Links *LinkRule `json:"links"`
}

// LinkRule says which links a richtext prop may contain.
type LinkRule struct {
	Protocols []string `json:"protocols"`
}

// ParseSchema reads a schema from JSON and checks that it is well formed.
// Unknown keys are rejected, so a misspelled constraint is an error and not
// a silently missing limit.
func ParseSchema(data []byte) (*Schema, error) {
	r := newReader(data)
	schema, err := readSchema(r)
	if err == nil {
		err = r.end()
	}
	if err != nil {
		return nil, fmt.Errorf("parse schema: %w", err)
	}

	if err := schema.check(); err != nil {
		return nil, err
	}
	return &schema, nil
}

func readSchema(r *reader) (s Schema, err error) {
	err = r.object(func(name string) (err error) {
		switch name {
		case "tessera":
			s.Tessera, err = r.integer()
		case "name":
			s.Name, err = r.str()
		case "version":
			s.Version, err = r.integer()
		case "limits":
			s.Limits, err = readLimits(r)
		case "root":
			s.Root, err = readBlock(r)
		case "blocks":
			s.Blocks, err = readMap(r, readBlock)
		case "migrations":
			s.Migrations, err = readList(r, readMigration)
		default:
			err = r.unknown(name)
		}
		return err
	})
	return s, err
}

func readLimits(r *reader) (l Limits, err error) {
	err = r.object(func(name string) (err error) {
		switch name {
		case "maxBlocks":
			l.MaxBlocks, err = r.integer()
		case "maxDepth":
			l.MaxDepth, err = r.integer()
		default:
			err = r.unknown(name)
		}
		return err
	})
	return l, err
}

func readBlock(r *reader) (b Block, err error) {
	err = r.object(func(name string) (err error) {
		switch name {
		case "label":
			b.Label, err = r.str()
		case "description":
			b.Description, err = r.str()
		case "props":
			b.Props, err = readMap(r, readProp)
		case "slots":
			b.Slots, err = readMap(r, readSlot)
		default:
			err = r.unknown(name)
		}
		return err
	})
	return b, err
}

func readSlot(r *reader) (s Slot, err error) {
	err = r.object(func(name string) (err error) {
		switch name {
		case "min":
			s.Min, err = r.integer()
		case "max":
			s.Max, err = r.intPtr()
		case "allow":
			s.Allow, err = readMap(r, readAllowRule)
		default:
			err = r.unknown(name)
		}
		return err
	})
	return s, err
}

func readAllowRule(r *reader) (a AllowRule, err error) {
	err = r.object(func(name string) (err error) {
		switch name {
		case "min":
			a.Min, err = r.integer()
		case "max":
			a.Max, err = r.intPtr()
		case "position":
			a.Position, err = r.str()
		default:
			err = r.unknown(name)
		}
		return err
	})
	return a, err
}

func readProp(r *reader) (p Prop, err error) {
	err = r.object(func(name string) (err error) {
		switch name {
		case "type":
			p.Type, err = r.str()
		case "label":
			p.Label, err = r.str()
		case "required":
			p.Required, err = r.boolean()
		case "maxLength":
			p.MaxLength, err = r.intPtr()
		case "protocols":
			p.Protocols, err = r.strs()
		case "hosts":
			p.Hosts, err = r.strs()
		case "options":
			p.Options, err = r.strs()
		case "default":
			p.Default, err = r.str()
		case "fields":
			p.Fields, err = readMap(r, readProp)
		case "of":
			p.Of, err = readPtr(r, readProp)
		case "minItems":
			p.MinItems, err = r.integer()
		case "maxItems":
			p.MaxItems, err = r.intPtr()
		case "nodes":
			p.Nodes, err = r.strs()
		case "marks":
			p.Marks, err = r.strs()
		case "links":
			p.Links, err = readPtr(r, readLinkRule)
		default:
			err = r.unknown(name)
		}
		return err
	})
	return p, err
}

func readLinkRule(r *reader) (l LinkRule, err error) {
	err = r.object(func(name string) (err error) {
		switch name {
		case "protocols":
			l.Protocols, err = r.strs()
		default:
			err = r.unknown(name)
		}
		return err
	})
	return l, err
}

// readPtr reads an object that may be left out: null gives nil.
func readPtr[T any](r *reader, read func(*reader) (T, error)) (*T, error) {
	if isNull, err := r.null(); isNull || err != nil {
		return nil, err
	}
	v, err := read(r)
	return &v, err
}

func (s *Schema) check() error {
	if s.Version < 1 {
		return fmt.Errorf("version: must be 1 or greater, got %d", s.Version)
	}
	if len(s.Name) == 0 {
		return fmt.Errorf("name: is required")
	}
	if s.Tessera != 1 {
		return fmt.Errorf("tessera: unsupported format version %d", s.Tessera)
	}
	if err := s.checkBlock("root", s.Root); err != nil {
		return err
	}
	for name, block := range s.Blocks {
		if err := s.checkBlock("blocks."+name, block); err != nil {
			return err
		}
	}
	return s.checkMigrations()
}

func (s *Schema) checkBlock(path string, b Block) error {
	for slotName, slot := range b.Slots {
		for blockType, rule := range slot.Allow {
			if _, ok := s.Blocks[blockType]; !ok {
				return fmt.Errorf("%s.slots.%s.allow: unknown block %q", path, slotName, blockType)
			}
			if rule.Position != "" && rule.Position != "first" {
				return fmt.Errorf("%s.slots.%s.allow.%s: unknown position %q", path, slotName, blockType, rule.Position)
			}
		}
	}
	for propName, prop := range b.Props {
		if err := s.checkProp(path+".props."+propName, prop); err != nil {
			return err
		}
	}
	return nil
}

func (s *Schema) checkProp(path string, p Prop) error {
	switch p.Type {
	case "string":
	case "richtext":
		if len(p.Nodes) == 0 {
			return fmt.Errorf("%s: richtext requires nodes", path)
		}
		for _, node := range p.Nodes {
			if node != "paragraph" {
				return fmt.Errorf("%s: unknown node type %q", path, node)
			}
		}
		if p.Links != nil && len(p.Links.Protocols) == 0 {
			return fmt.Errorf("%s: links requires protocols", path)
		}
	case "url":
		if len(p.Protocols) == 0 {
			return fmt.Errorf("%s: url requires protocols", path)
		}
	case "enum":
		if len(p.Options) == 0 {
			return fmt.Errorf("%s: enum requires options", path)
		}
	case "object":
		if len(p.Fields) == 0 {
			return fmt.Errorf("%s: object requires fields", path)
		}
		for name, field := range p.Fields {
			if err := s.checkProp(path+".fields."+name, field); err != nil {
				return err
			}
		}
	case "list":
		if p.Of == nil {
			return fmt.Errorf("%s: list requires of", path)
		}
		err := s.checkProp(path+".of", *p.Of)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("%s: unknown property type %q", path, p.Type)
	}
	return nil
}
