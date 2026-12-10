package module

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The OpenTofu module carries the same message template as heredocs in its
// locals.tf (notification_template, and notification_detail_line for the
// detail labels). The live notifications scenario proves both engines
// deliver one message, but only for the alerts it fires; this test holds the
// texts byte for byte on every run, so a change to one (a title fallback, a
// body line, the detail line) cannot ship without the other.
func TestOpenTofuTemplateIsThePulumiTemplatesTwin(t *testing.T) {
	locals, err := os.ReadFile(filepath.Join("..", "..", "tf", "locals.tf"))
	if err != nil {
		t.Fatal(err)
	}
	heredoc := func(name string) string {
		t.Helper()
		match := regexp.MustCompile(`(?s)` + name + ` += <<EOT\n(.*?)EOT\n`).FindSubmatch(locals)
		if match == nil {
			t.Fatalf("locals.tf has no %s heredoc", name)
		}
		return string(match[1])
	}
	template, detailLine := heredoc("notification_template"), heredoc("notification_detail_line")

	for _, labels := range [][]string{nil, {"app", "route", "rpc"}} {
		// OpenTofu renders no detail text without labels, and otherwise the
		// detail line (trimsuffix drops the heredoc's own newline) with the
		// names quoted and space separated.
		details := ""
		if len(labels) > 0 {
			details = strings.ReplaceAll(strings.TrimSuffix(detailLine, "\n"),
				"${local.notification_detail_names}", quotedLabelNames(labels))
		}
		tofu := strings.NewReplacer(
			"${local.notification_env_label}", "environment",
			"${local.notification_component_label}", "component",
			"${local.notification_details}", details,
		).Replace(template)
		if pulumi := notificationTemplate("environment", "component", labels); tofu != pulumi {
			t.Errorf("with detail labels %v the two engines' message templates differ\nOpenTofu:\n%s\nPulumi:\n%s", labels, tofu, pulumi)
		}
	}
}
