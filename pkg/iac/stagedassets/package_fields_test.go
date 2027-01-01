package stagedassets

import (
	"strings"
	"testing"

	"github.com/plantonhq/planton/pkg/catalogkindreflect"
)

// TestEveryKindDeclaresAtMostOnePackage holds every catalog kind to the
// staging contract: at most one OciPackage field, reached through singular
// messages, because staging stages one package per target and finds it only
// there. A new kind that takes a package passes with no edit here.
func TestEveryKindDeclaresAtMostOnePackage(t *testing.T) {
	for kind, template := range catalogkindreflect.ToMessageMap {
		paths := packageFieldPaths(template.ProtoReflect().Descriptor())
		if len(paths) > 1 {
			t.Errorf("%s declares %d packages (%s): staging places one package per target", kind, len(paths), strings.Join(paths, ", "))
		}
		for _, path := range paths {
			if strings.Contains(path, "[]") {
				t.Errorf("%s declares a package inside a list or map (%s): staging finds a package only through singular fields", kind, path)
			}
		}
	}
}
