package core

import "testing"

// A tiny schema with one block "b" that has a prop of every type.
const propsSchema = `{"tessera":1,"name":"t","version":1,
	"root":{"slots":{"main":{"allow":{"b":{}}}}},
	"blocks":{"b":{"props":{
		"title": {"type":"string","required":true,"maxLength":5},
		"size":  {"type":"enum","options":["s","m"]},
		"link":  {"type":"url","protocols":["https","mailto"]},
		"image": {"type":"url","protocols":["https"],"hosts":["cdn.example.com"]},
		"meta":  {"type":"object","fields":{"alt":{"type":"string","required":true}}},
		"tags":  {"type":"list","minItems":1,"maxItems":2,"of":{"type":"string","maxLength":3}},
		"body":  {"type":"richtext","maxLength":10,"nodes":["paragraph"],
		          "marks":["bold"],"links":{"protocols":["https"]}},
		"plain": {"type":"richtext","nodes":["paragraph"]}
	}}}}`

// propIssues validates a page with a single "b" block that has the given props.
func propIssues(t *testing.T, props string) []Issue {
	t.Helper()
	s, err := ParseSchema([]byte(propsSchema))
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	return s.Validate([]byte(`{"tessera":1,"schema":"t","schemaVersion":1,
		"root":{"slots":{"main":[{"id":"a","type":"b","props":` + props + `}]}}}`))
}

const p = "root.slots.main[0].props." // every path below starts with this

func TestValidateProps(t *testing.T) {
	cases := map[string]struct {
		props string
		wants []want
	}{
		"valid": {`{"title":"Hi","size":"m","link":"mailto:a@example.com",
			"image":"https://cdn.example.com/a.png","meta":{"alt":"x"},"tags":["a","b"],
			"body":[{"type":"paragraph","children":[
				{"text":"Hi "},{"text":"you","marks":["bold"],"href":"https://example.com"}]}]}`, nil},

		"no props at all":        {`null`, []want{{"missing_prop", p + "title"}}},
		"required string empty":  {`{"title":""}`, []want{{"missing_prop", p + "title"}}},
		"string is a number":     {`{"title":5}`, []want{{"invalid_type", p + "title"}}},
		"string is null":         {`{"title":null}`, []want{{"invalid_type", p + "title"}}},
		"string counts letters":  {`{"title":"привет"}`, []want{{"string_too_long", p + "title"}}},
		"string of five letters": {`{"title":"приве"}`, nil},

		"enum bad option": {`{"title":"a","size":"xl"}`, []want{{"invalid_option", p + "size"}}},

		"object is a string":   {`{"title":"a","meta":"x"}`, []want{{"invalid_type", p + "meta"}}},
		"object missing field": {`{"title":"a","meta":{}}`, []want{{"missing_prop", p + "meta.alt"}}},
		"object unknown field": {`{"title":"a","meta":{"alt":"x","on":"y"}}`, []want{{"unknown_prop", p + "meta.on"}}},
		"list is a string":     {`{"title":"a","tags":"x"}`, []want{{"invalid_type", p + "tags"}}},
		"list too short":       {`{"title":"a","tags":[]}`, []want{{"list_too_short", p + "tags"}}},
		"list too long":        {`{"title":"a","tags":["a","b","c"]}`, []want{{"list_too_long", p + "tags"}}},
		"list item is checked": {`{"title":"a","tags":["a","long"]}`, []want{{"string_too_long", p + "tags[1]"}}},
		"several problems at once": {`{"title":"toolong","size":"xl"}`, []want{
			{"invalid_option", p + "size"}, {"string_too_long", p + "title"}}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			checkIssues(t, propIssues(t, c.props), c.wants)
		})
	}
}

func TestValidateURL(t *testing.T) {
	cases := map[string]struct {
		prop, value, code string // code "" means the link is fine
	}{
		"https":               {"link", "https://example.com/a?b=c#d", ""},
		"mailto":              {"link", "mailto:a@example.com", ""},
		"upper case protocol": {"link", "HTTPS://example.com", ""},
		"allowed host":        {"image", "https://CDN.example.com/a.png", ""},

		"javascript":             {"link", "javascript:alert(1)", "url_protocol_not_allowed"},
		"javascript upper case":  {"link", "JaVaScRiPt:alert(1)", "url_protocol_not_allowed"},
		"data":                   {"link", "data:text/html,<script>alert(1)</script>", "url_protocol_not_allowed"},
		"http when only https":   {"link", "http://example.com", "url_protocol_not_allowed"},
		"relative":               {"link", "/admin", "url_protocol_not_allowed"},
		"protocol relative":      {"link", "//evil.example.net", "url_protocol_not_allowed"},
		"empty":                  {"link", "", "url_protocol_not_allowed"},
		"tab inside protocol":    {"link", "java\\tscript:alert(1)", "invalid_url"},
		"leading space":          {"link", " https://example.com", "invalid_url"},
		"newline":                {"link", "https://example.com\\n", "invalid_url"},
		"backslash":              {"link", "https:\\\\\\\\evil.example.net", "invalid_url"},
		"space in path":          {"link", "https://example.com/a b", "invalid_url"},
		"backslash in path":      {"link", "https://example.com/a\\\\b", "invalid_url"},
		"no host":                {"link", "https:evil", "invalid_url"},
		"user name":              {"link", "https://user@example.com", "invalid_url"},
		"other host":             {"image", "https://tracker.example.net/p.gif", "url_host_not_allowed"},
		"host as user name":      {"image", "https://cdn.example.com@evil.example.net/", "invalid_url"},
		"host as subdomain":      {"image", "https://cdn.example.com.evil.example.net/", "url_host_not_allowed"},
		"host with another port": {"image", "https://cdn.example.com:8443/a.png", "url_host_not_allowed"},
		"host with trailing dot": {"image", "https://cdn.example.com./a.png", "url_host_not_allowed"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var wants []want
			if c.code != "" {
				wants = []want{{c.code, p + c.prop}}
			}
			checkIssues(t, propIssues(t, `{"title":"a","`+c.prop+`":"`+c.value+`"}`), wants)
		})
	}
}

func TestValidateRichtext(t *testing.T) {
	const b = p + "body"
	para := func(runs string) string { return `[{"type":"paragraph","children":[` + runs + `]}]` }

	cases := map[string]struct {
		prop, value string
		wants       []want
	}{
		"empty text is fine":    {"body", `[]`, nil},
		"empty paragraph":       {"body", para(``), nil},
		"html string":           {"body", `"<p>Hi</p>"`, []want{{"invalid_type", b}}},
		"paragraph is a string": {"body", `["Hi"]`, []want{{"invalid_type", b + "[0]"}}},
		"unknown node":          {"body", `[{"type":"script","children":[]}]`, []want{{"unknown_node", b + "[0]"}}},
		"node without type":     {"body", `[{"children":[]}]`, []want{{"unknown_node", b + "[0]"}}},
		"node extra key": {"body", `[{"type":"paragraph","children":[],"style":"x"}]`,
			[]want{{"unknown_prop", b + "[0].style"}}},
		"children missing": {"body", `[{"type":"paragraph"}]`, []want{{"invalid_type", b + "[0].children"}}},
		"run is a string":  {"body", para(`"Hi"`), []want{{"invalid_type", b + "[0].children[0]"}}},
		"run without text": {"body", para(`{}`), []want{{"invalid_type", b + "[0].children[0].text"}}},
		"run extra key": {"body", para(`{"text":"a","html":"<b>"}`),
			[]want{{"unknown_prop", b + "[0].children[0].html"}}},
		"mark not allowed": {"body", para(`{"text":"a","marks":["bold","italic"]}`),
			[]want{{"mark_not_allowed", b + "[0].children[0].marks[1]"}}},
		"mark repeated": {"body", para(`{"text":"a","marks":["bold","bold"]}`),
			[]want{{"mark_not_allowed", b + "[0].children[0].marks[1]"}}},
		"marks is a string": {"body", para(`{"text":"a","marks":"bold"}`),
			[]want{{"invalid_type", b + "[0].children[0].marks"}}},
		"javascript link": {"body", para(`{"text":"a","href":"javascript:alert(1)"}`),
			[]want{{"url_protocol_not_allowed", b + "[0].children[0].href"}}},
		"link is a number": {"body", para(`{"text":"a","href":1}`),
			[]want{{"invalid_type", b + "[0].children[0].href"}}},
		"length is the sum of runs": {"body", para(`{"text":"123456"},{"text":"78901"}`),
			[]want{{"string_too_long", b}}},
		"ten letters fit": {"body", para(`{"text":"12345"},{"text":"67890"}`), nil},

		"link where links are off": {"plain", para(`{"text":"a","href":"https://example.com"}`),
			[]want{{"link_not_allowed", p + "plain[0].children[0].href"}}},
		"mark where marks are off": {"plain", para(`{"text":"a","marks":["bold"]}`),
			[]want{{"mark_not_allowed", p + "plain[0].children[0].marks[0]"}}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			checkIssues(t, propIssues(t, `{"title":"a","`+c.prop+`":`+c.value+`}`), c.wants)
		})
	}
}
