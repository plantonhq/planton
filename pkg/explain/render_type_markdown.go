package explain

import (
	"fmt"
	"strings"
)

// TypeMarkdownOptions carries what a shared message's page needs beyond the
// message itself.
type TypeMarkdownOptions struct {
	// UsedBy lists the kinds whose spec holds the message, at any depth,
	// sorted. Kind names, never paths (the catalog indexes own the mapping).
	UsedBy []string
	// SharedTypeLink names the page of another shared message the message
	// holds, relative to this page, or "" for one this page expands itself.
	SharedTypeLink func(messageType string) string
}

// RenderTypeMarkdown formats one message shared by many kinds (an operator's
// resource type, one of Kubernetes' own) as its own reference page, so every
// kind that holds it links here instead of repeating it. The grammar is the
// kind page's (RenderMarkdown), with paths relative to the message:
//
//	# <MessageName>     -- H1 is the message's short name
//	## Fields           -- one table row per field, dotted paths from the message
//	## Field Details    -- one `### <path>` block per field
//	## Validation Rules -- the message's cross-field rules
//	## Used By          -- the kinds that hold it
//
// Output is byte-deterministic for identical descriptors.
func RenderTypeMarkdown(fullName, doc string, fields []Field, rules []Rule, opts TypeMarkdownOptions) string {
	var b strings.Builder
	short := fullName[strings.LastIndex(fullName, ".")+1:]
	fmt.Fprintf(&b, "# %s\n\n", short)
	b.WriteString("> Generated from the protobuf schema by `make generate-reference` -- do not\n")
	b.WriteString("> edit by hand. To change a fact on this page, change the proto field comment\n")
	b.WriteString("> or validation rule it is derived from, then regenerate.\n\n")
	fmt.Fprintf(&b, "**Message**: `%s` -- described once here; every kind that holds it links to this page.\n\n", fullName)
	if doc != "" {
		b.WriteString(strings.TrimSpace(doc))
		b.WriteString("\n\n")
	}

	link := opts.SharedTypeLink
	if link == nil {
		link = func(string) string { return "" }
	}
	rows := flattenLinked("", fields, authoredName, link)
	if len(rows) > 0 {
		b.WriteString("## Fields\n\n")
		writeFieldTable(&b, rows)
		b.WriteString("\n## Field Details\n\n")
		for _, row := range rows {
			writeFieldDetail(&b, row)
		}
	}

	if len(rules) > 0 {
		b.WriteString("## Validation Rules\n\n")
		for _, rule := range rules {
			if rule.Id != "" {
				fmt.Fprintf(&b, "- `%s`: %s\n", rule.Id, flattenText(rule.Message))
			} else {
				fmt.Fprintf(&b, "- %s\n", flattenText(rule.Message))
			}
		}
		b.WriteString("\n")
	}

	if len(opts.UsedBy) > 0 {
		b.WriteString("## Used By\n\n")
		for _, kind := range opts.UsedBy {
			fmt.Fprintf(&b, "- %s\n", kind)
		}
		b.WriteString("\n")
	}

	return strings.TrimRight(b.String(), "\n") + "\n"
}
