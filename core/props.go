package core

import (
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

// fields checks a set of named values against their definitions.
// It is used for the props of a block and for the fields of an object.
func (v *validator) fields(path string, defs map[string]Prop, values map[string]any) {
	for _, name := range sortedKeys(values) {
		if _, ok := defs[name]; !ok {
			v.add(path+"."+name, "unknown_prop", fmt.Sprintf("unknown property %q", name))
		}
	}
	for _, name := range sortedKeys(defs) {
		def := defs[name]
		value, ok := values[name]
		if !ok {
			if def.Required {
				v.add(path+"."+name, "missing_prop", fmt.Sprintf("property %q is required", name))
			}
			continue
		}
		v.value(path+"."+name, def, value)
	}
}

// value checks one value against its definition.
func (v *validator) value(path string, def Prop, value any) {
	switch def.Type {
	case "string":
		s, ok := value.(string)
		if !ok {
			v.wrongType(path, "a string")
			return
		}
		if def.Required && s == "" {
			v.add(path, "missing_prop", "a required string must not be empty")
		}
		if n := utf8.RuneCountInString(s); def.MaxLength != nil && n > *def.MaxLength {
			v.add(path, "string_too_long",
				fmt.Sprintf("%d characters, at most %d allowed", n, *def.MaxLength))
		}

	case "enum":
		s, ok := value.(string)
		if !ok {
			v.wrongType(path, "a string")
			return
		}
		if !contains(def.Options, s) {
			v.add(path, "invalid_option",
				fmt.Sprintf("%q is not one of %s", s, strings.Join(def.Options, ", ")))
		}

	case "url":
		s, ok := value.(string)
		if !ok {
			v.wrongType(path, "a string")
			return
		}
		v.url(path, s, def.Protocols, def.Hosts)

	case "object":
		m, ok := value.(map[string]any)
		if !ok {
			v.wrongType(path, "an object")
			return
		}
		v.fields(path, def.Fields, m)

	case "list":
		items, ok := value.([]any)
		if !ok {
			v.wrongType(path, "a list")
			return
		}
		if len(items) < def.MinItems {
			v.add(path, "list_too_short",
				fmt.Sprintf("%d items, at least %d required", len(items), def.MinItems))
		}
		if def.MaxItems != nil && len(items) > *def.MaxItems {
			v.add(path, "list_too_long",
				fmt.Sprintf("%d items, at most %d allowed", len(items), *def.MaxItems))
		}
		for i, item := range items {
			v.value(fmt.Sprintf("%s[%d]", path, i), *def.Of, item)
		}

	case "richtext":
		v.richtext(path, def, value)
	}
}

func (v *validator) wrongType(path, expected string) {
	v.add(path, "invalid_type", "must be "+expected)
}

// url checks a link. The rules are deliberately strict, because a link is the
// easiest way to smuggle a script or a tracker into a page:
//   - no spaces, control characters or backslashes (browsers quietly "fix"
//     them, so "java\tscript:" would turn into "javascript:");
//   - the protocol must be listed in the schema, so relative links and
//     "//host" links are rejected too;
//   - http and https links need a host and must not carry "user@";
//   - if the schema lists hosts, the host must be one of them, port included.
func (v *validator) url(path, raw string, protocols, hosts []string) {
	for _, r := range raw {
		if r <= ' ' || r == 0x7f || r == '\\' {
			v.add(path, "invalid_url", "must not contain spaces, control characters or backslashes")
			return
		}
	}
	u, err := url.Parse(raw)
	if err != nil {
		v.add(path, "invalid_url", "is not a valid URL")
		return
	}
	if !contains(protocols, u.Scheme) {
		v.add(path, "url_protocol_not_allowed",
			fmt.Sprintf("protocol %q is not one of %s", u.Scheme, strings.Join(protocols, ", ")))
		return
	}
	web := u.Scheme == "http" || u.Scheme == "https"
	if web && (u.Host == "" || u.User != nil) {
		v.add(path, "invalid_url", "must have a host and no user name")
		return
	}
	if len(hosts) > 0 && !contains(hosts, strings.ToLower(u.Host)) {
		v.add(path, "url_host_not_allowed",
			fmt.Sprintf("host %q is not one of %s", u.Host, strings.Join(hosts, ", ")))
	}
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}
