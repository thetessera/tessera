package core

import (
	"fmt"
	"unicode/utf8"
)

// richtext checks formatted text. It is stored as structure, never as HTML:
//
//	[ {"type": "paragraph", "children": [ {"text": "Hi", "marks": ["bold"]} ]} ]
//
// A paragraph is a list of runs. A run is a piece of text with optional marks
// (bold, italic) and an optional link.
func (v *validator) richtext(path string, def Prop, value any) {
	nodes, ok := value.([]any)
	if !ok {
		v.wrongType(path, "a list of paragraphs")
		return
	}
	length := 0
	for i, raw := range nodes {
		nodePath := fmt.Sprintf("%s[%d]", path, i)
		node, ok := raw.(map[string]any)
		if !ok {
			v.wrongType(nodePath, "an object")
			continue
		}
		v.onlyKeys(nodePath, node, "type", "children")
		kind, _ := node["type"].(string)
		if !contains(def.Nodes, kind) {
			v.add(nodePath, "unknown_node", fmt.Sprintf("unknown node type %q", kind))
			continue
		}
		children, ok := node["children"].([]any)
		if !ok {
			v.wrongType(nodePath+".children", "a list")
			continue
		}
		for j, raw := range children {
			length += v.run(fmt.Sprintf("%s.children[%d]", nodePath, j), def, raw)
		}
	}
	if def.Required && length == 0 {
		v.add(path, "missing_prop", "required text must not be empty")
	}
	if def.MaxLength != nil && length > *def.MaxLength {
		v.add(path, "string_too_long",
			fmt.Sprintf("%d characters, at most %d allowed", length, *def.MaxLength))
	}
}

// run checks one piece of text and returns its length in characters.
func (v *validator) run(path string, def Prop, raw any) int {
	run, ok := raw.(map[string]any)
	if !ok {
		v.wrongType(path, "an object")
		return 0
	}
	v.onlyKeys(path, run, "text", "marks", "href")

	text, ok := run["text"].(string)
	if !ok {
		v.wrongType(path+".text", "a string")
	}

	if raw, ok := run["marks"]; ok {
		marks, isList := raw.([]any)
		if !isList {
			v.wrongType(path+".marks", "a list")
		}
		seen := map[string]bool{}
		for i, raw := range marks {
			mark, _ := raw.(string)
			if !contains(def.Marks, mark) || seen[mark] {
				v.add(fmt.Sprintf("%s.marks[%d]", path, i), "mark_not_allowed",
					fmt.Sprintf("mark %q is not allowed here or is repeated", mark))
			}
			seen[mark] = true
		}
	}

	if raw, ok := run["href"]; ok {
		href, isString := raw.(string)
		switch {
		case def.Links == nil:
			v.add(path+".href", "link_not_allowed", "links are not allowed in this text")
		case !isString:
			v.wrongType(path+".href", "a string")
		default:
			v.url(path+".href", href, def.Links.Protocols, nil)
		}
	}
	return utf8.RuneCountInString(text)
}

// onlyKeys reports every key of m that is not in the allowed list.
func (v *validator) onlyKeys(path string, m map[string]any, allowed ...string) {
	for _, key := range sortedKeys(m) {
		if !contains(allowed, key) {
			v.add(path+"."+key, "unknown_prop", fmt.Sprintf("unknown key %q", key))
		}
	}
}
