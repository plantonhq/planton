package explain

import (
	"fmt"
	"strings"

	"github.com/plantonhq/planton/shared/options"
)

// Render formats a report as human-readable reference text, in the visual
// grain of `kubectl explain`: an uppercase header block, then the field tree
// with documentation indented under each field. Machine consumers use the
// JSON report; this view is for people reading a terminal.
func Render(report *Report) string {
	var b strings.Builder

	writeHeader(&b, "KIND", report.Kind)
	if report.ApiVersion != "" {
		writeHeader(&b, "VERSION", report.ApiVersion)
	}
	if report.Path != "" {
		writeHeader(&b, "PATH", report.Path)
	}

	if report.Field != nil {
		b.WriteString("\n")
		renderFieldTree(&b, *report.Field, 0, true)
		return b.String()
	}

	if report.Doc != "" {
		b.WriteString("\nDESCRIPTION:\n")
		writeIndented(&b, report.Doc, 1)
	}
	// The envelope skeleton grounds the one thing no field listing teaches:
	// what the top level of the manifest looks like.
	b.WriteString("\nMANIFEST:\n")
	writeIndented(&b, "apiVersion: "+report.ApiVersion, 1)
	writeIndented(&b, "kind: "+report.Kind, 1)
	writeIndented(&b, "metadata:", 1)
	writeIndented(&b, "name: <resource-name>", 2)
	writeIndented(&b, "spec:", 1)
	writeIndented(&b, "<the fields below>", 2)
	if len(report.SpecRules) > 0 {
		b.WriteString("\nRULES:\n")
		for _, rule := range report.SpecRules {
			writeIndented(&b, "- "+rule.Message, 1)
		}
	}
	if essentials := essentialRows(report.Spec); len(essentials) > 0 {
		b.WriteString("\nESSENTIAL SETTINGS (most deployments set these; every setting is under SPEC):\n")
		for _, row := range essentials {
			writeIndented(&b, fmt.Sprintf("%s <%s>", strings.TrimPrefix(row.Path, "spec."), row.Field.Type), 1)
			if sentence := firstSentence(row.Field.Doc); sentence != "" {
				writeIndented(&b, sentence, 2)
			}
		}
	}
	if len(report.Spec) > 0 {
		b.WriteString("\nSPEC:\n")
		for _, f := range report.Spec {
			renderFieldTree(&b, f, 1, false)
		}
	}
	if len(report.Outputs) > 0 {
		b.WriteString("\nOUTPUTS (reference as valueFrom fieldPath: status.outputs.<name>):\n")
		for _, f := range report.Outputs {
			renderFieldTree(&b, f, 1, false)
		}
	}
	return b.String()
}

func writeHeader(b *strings.Builder, key, value string) {
	fmt.Fprintf(b, "%-9s%s\n", key+":", value)
}

// renderFieldTree prints one field and its children. expandEnumDocs is true
// only for the single-field view, where per-value documentation is the point
// of the drill-down; in tree views enum values list inline to keep the tree
// scannable.
func renderFieldTree(b *strings.Builder, f Field, depth int, expandEnumDocs bool) {
	var markers []string
	if f.Required {
		markers = append(markers, "-required-")
	}
	if f.Optional {
		markers = append(markers, "-optional-")
	}
	if f.Sensitive {
		markers = append(markers, "(sensitive)")
	}
	if f.SecretHome != "" {
		markers = append(markers, "(no secrets: use "+f.SecretHome+")")
	}
	if f.SecretByName != "" {
		markers = append(markers, "(by name: "+f.SecretByName+")")
	}
	if f.Provenance != "" {
		markers = append(markers, "("+f.Provenance+")")
	}
	if f.Essential {
		markers = append(markers, "(essential)")
	}
	line := fmt.Sprintf("%s <%s>", f.Name, f.Type)
	if len(markers) > 0 {
		line += " " + strings.Join(markers, " ")
	}
	writeIndented(b, line, depth)

	body := depth + 1
	if f.Doc != "" {
		writeIndented(b, f.Doc, body)
	}
	if f.SecretHome != "" {
		writeIndented(b, "secrets: stored where anyone who can view the resource reads it, so a secret reference ($secret/...) here is refused -- put a secret in "+f.SecretHome, body)
	}
	if f.SecretByName != "" {
		writeIndented(b, "by name: "+secretByNameSentence(f, ""), body)
	}
	if f.RecommendedDefault != "" {
		writeIndented(b, "default: "+f.RecommendedDefault, body)
	}
	if targets := f.referenceSummary(""); targets != "" {
		writeIndented(b, "references: "+targets, body)
	}
	if len(f.Enum) > 0 {
		switch {
		case expandEnumDocs:
			writeIndented(b, "values (use exactly as shown):", body)
			for _, v := range f.Enum {
				writeIndented(b, "- "+v.Name, body+1)
				if v.Doc != "" {
					writeIndented(b, v.Doc, body+2)
				}
			}
		// Catalog-scale enums (the catalog kind list is 400+) would
		// bury every other field in a tree view; name the count and the
		// drill-down instead.
		case len(f.Enum) > 15:
			writeIndented(b, fmt.Sprintf("values: <%d values -- drill into this field to list them>", len(f.Enum)), body)
		default:
			names := make([]string, 0, len(f.Enum))
			for _, v := range f.Enum {
				names = append(names, v.Name)
			}
			writeIndented(b, "values: "+strings.Join(names, ", "), body)
		}
	}
	for _, constraint := range f.Constraints {
		writeIndented(b, "rule: "+constraint, body)
	}
	if len(f.Fields) > 0 {
		for _, child := range f.Fields {
			// Per-value enum documentation expands only on the field the
			// user asked about; a nested catalog-scale enum (400+ kinds,
			// each with prose) would otherwise bury the answer.
			renderFieldTree(b, child, body, false)
		}
	}
	b.WriteString("\n")
}

const indentUnit = "  "

func writeIndented(b *strings.Builder, text string, depth int) {
	prefix := strings.Repeat(indentUnit, depth)
	for _, line := range strings.Split(text, "\n") {
		if line == "" {
			b.WriteString("\n")
			continue
		}
		b.WriteString(prefix + line + "\n")
	}
}

// secretByNameSentence says how a platform delivers a by-name secret field's
// secret, per its store's contract, naming the sibling in the given quote (a
// backtick for markdown, nothing for the terminal).
func secretByNameSentence(f Field, quote string) string {
	sibling := quote + f.SecretByName + quote
	switch f.SecretByNameStore {
	case options.SecretByNameStore_azure_key_vault.String():
		reader := quote + f.SecretByNameReader + quote
		what := "the secret's Key Vault URI"
		if f.SecretByNameSiblingNamesIdentity {
			what += " and that identity"
		}
		return "when the secret a reference names already lives in the organization's own Azure Key Vault and " +
			reader + " names exactly one user-assigned identity, a platform may put " + what + " in " + sibling +
			" instead, which that identity reads (so it must be allowed to read the secret), so the value never " +
			"passes through the platform or the module"
	case options.SecretByNameStore_aws_secrets_manager.String():
		reader := quote + f.SecretByNameReader + quote
		what := "the secret's ARN"
		if f.SecretByNameSiblingNamesKey {
			what += " (and the JSON key to read, if any)"
		}
		return "when the secret a reference names already lives in the organization's own AWS Secrets Manager, a " +
			"platform may put " + what + " in " + sibling + " instead, which the role " + reader + " names reads " +
			"(so it must be allowed to read the secret), so the value never passes through the platform or the module"
	default:
		return "when the secret a reference names already lives in a store the workload reads itself, a platform may put " +
			"the store's own name for it in " + sibling + " instead, so the value never passes through the platform or the module"
	}
}

// essentialRows lists the spec's essential settings, depth-first in
// declaration order, each with its dotted authored path.
func essentialRows(spec []Field) []flatField {
	var out []flatField
	for _, row := range flattenFields("spec", spec, authoredName) {
		if row.Field.Essential {
			out = append(out, row)
		}
	}
	return out
}

// firstSentence is the opening sentence of a field's documentation, on one
// line: the summary an index of settings shows beside each path.
func firstSentence(doc string) string {
	text := flattenText(doc)
	if i := strings.Index(text, ". "); i >= 0 {
		return text[:i+1]
	}
	return text
}
