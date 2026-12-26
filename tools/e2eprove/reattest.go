package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"sigs.k8s.io/yaml"

	"github.com/plantonhq/planton/pkg/catalogbundle"
	"github.com/plantonhq/planton/pkg/downloads/modulefiles"
	"github.com/plantonhq/planton/pkg/e2e/profile"
	proofv1 "github.com/plantonhq/planton/qa/catalogkindproofrecord/v1"
	"github.com/plantonhq/planton/shared"
)

// labelKeyRename is a rename of the identity keys modules stamp on what they
// create, as data: exact keys renamed, key prefixes renamed, and keys
// dropped. It is the whole of what a re-attestation may forgive; any other
// difference between the proven module and today's sends the kind to a
// live run.
type labelKeyRename struct {
	// Keys are exact keys, matched only where the next character cannot
	// continue a key, so planton.ai/name never matches planton.ai/namespace.
	Keys []renamePair `json:"keys"`
	// Prefixes are key prefixes, applied after every exact key.
	Prefixes []renamePair `json:"prefixes"`
	// Dropped are keys the rename removed. Only an entry that sets one of
	// them to "true" is forgiven, never one carrying any other value.
	Dropped []droppedKey `json:"dropped"`
	// DroppedLines are whole lines the rename removed, matched exactly after
	// trimming (a list element such as a DigitalOcean tag string).
	DroppedLines []string `json:"dropped_lines"`
	// Protect are strings no prefix may rewrite, such as an API group's
	// version (planton.ai/v1 is a CRD's apiVersion, not a label key).
	Protect []string `json:"protect"`
}

type renamePair struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Only, when set, limits the pair to one provider's modules.
	Only string `json:"only,omitempty"`
	// MapKey limits the pair to a map key: the match must be followed by an
	// "=", so an output or a variable of the same name is never renamed.
	MapKey bool `json:"map_key,omitempty"`
}

type droppedKey struct {
	Key  string `json:"key"`
	Only string `json:"only,omitempty"`
}

// forProvider is the rename as it applies to one provider's modules.
func (r *labelKeyRename) forProvider(provider string) *labelKeyRename {
	keep := func(only string) bool { return only == "" || only == provider }
	out := &labelKeyRename{DroppedLines: r.DroppedLines, Protect: r.Protect}
	for _, p := range r.Keys {
		if keep(p.Only) {
			out.Keys = append(out.Keys, p)
		}
	}
	for _, p := range r.Prefixes {
		if keep(p.Only) {
			out.Prefixes = append(out.Prefixes, p)
		}
	}
	for _, d := range r.Dropped {
		if keep(d.Only) {
			out.Dropped = append(out.Dropped, d)
		}
	}
	return out
}

func loadLabelKeyRename(path string) (*labelKeyRename, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	rename := &labelKeyRename{}
	if err := yaml.UnmarshalStrict(content, rename); err != nil {
		return nil, fmt.Errorf("reading the rename %s: %w", path, err)
	}
	if len(rename.Keys)+len(rename.Prefixes) == 0 {
		return nil, fmt.Errorf("the rename %s names no keys", path)
	}
	return rename, nil
}

var whitespaceRun = regexp.MustCompile(`[ \t]+`)

// normalizeWhitespace collapses every run of spaces and tabs to one space,
// trims each line and leaves out comment-only lines and blank lines, so
// `tofu fmt` re-aligning an `=`, or a reworded comment, never reads as a
// change: OpenTofu reads neither.
func normalizeWhitespace(content string) string {
	var kept []string
	inBlock := false
	for _, line := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(whitespaceRun.ReplaceAllString(line, " "))
		switch {
		case inBlock:
			if strings.Contains(line, "*/") {
				inBlock = false
			}
			continue
		case strings.HasPrefix(line, "/*"):
			inBlock = !strings.Contains(line, "*/")
			continue
		case line == "", strings.HasPrefix(line, "#"), strings.HasPrefix(line, "//"):
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

// apply turns a file of the proven module into what the rename alone would
// make of it: dropped marker entries removed and keys renamed.
func (r *labelKeyRename) apply(content string) string {
	for _, d := range r.Dropped {
		marker := regexp.MustCompile(`(?m)^[ \t]*"?` + regexp.QuoteMeta(d.Key) + `"?[ \t]*[=:][ \t]*"true"[ \t]*,?[ \t]*\n`)
		content = marker.ReplaceAllString(content, "")
	}
	if len(r.DroppedLines) > 0 {
		var kept []string
		for _, line := range strings.SplitAfter(content, "\n") {
			drop := false
			for _, d := range r.DroppedLines {
				if strings.TrimSpace(line) == d {
					drop = true
				}
			}
			if !drop {
				kept = append(kept, line)
			}
		}
		content = strings.Join(kept, "")
	}
	keys := append([]renamePair(nil), r.Keys...)
	sort.SliceStable(keys, func(i, j int) bool { return len(keys[i].From) > len(keys[j].From) })
	for _, pair := range keys {
		tail := `([^A-Za-z0-9_.\-]|$)`
		if pair.MapKey {
			tail = `([ \t]*=)`
		}
		exact := regexp.MustCompile(regexp.QuoteMeta(pair.From) + tail)
		content = exact.ReplaceAllString(content, strings.ReplaceAll(pair.To, "$", "$$")+"${1}")
	}
	prefixes := append([]renamePair(nil), r.Prefixes...)
	sort.SliceStable(prefixes, func(i, j int) bool { return len(prefixes[i].From) > len(prefixes[j].From) })
	for i, keep := range r.Protect {
		content = strings.ReplaceAll(content, keep, fmt.Sprintf("\x00protected%d\x00", i))
	}
	for _, pair := range prefixes {
		content = strings.ReplaceAll(content, pair.From, pair.To)
	}
	for i, keep := range r.Protect {
		content = strings.ReplaceAll(content, fmt.Sprintf("\x00protected%d\x00", i), keep)
	}
	return content
}

// renamedSource reads another source with the rename applied to every file,
// so a digest computed through it is the digest the rename alone produces.
// With normalize, whitespace is normalized too (module files only: YAML
// keeps its indentation).
type renamedSource struct {
	base      modulefiles.Source
	rename    *labelKeyRename
	normalize bool
}

func (s renamedSource) Tracked(path string) ([]string, error) { return s.base.Tracked(path) }

func (s renamedSource) Read(path string) ([]byte, error) {
	content, err := s.base.Read(path)
	if err != nil {
		return nil, err
	}
	renamed := s.rename.apply(string(content))
	if s.normalize {
		renamed = normalizeWhitespace(renamed)
	}
	return []byte(renamed), nil
}

// normalizedSource reads another source with whitespace normalized, the same
// way renamedSource leaves its files.
type normalizedSource struct{ base modulefiles.Source }

func (s normalizedSource) Tracked(path string) ([]string, error) { return s.base.Tracked(path) }

func (s normalizedSource) Read(path string) ([]byte, error) {
	content, err := s.base.Read(path)
	if err != nil {
		return nil, err
	}
	return []byte(normalizeWhitespace(string(content))), nil
}

// moduleDifference reports the first difference between the proven module
// with the rename applied and today's, or "" when there is none.
func moduleDifference(proven, today modulefiles.Source, rename *labelKeyRename, dir string) (string, error) {
	before, err := modulefiles.Executed(renamedSource{base: proven, rename: rename, normalize: true}, dir)
	if err != nil {
		return "", err
	}
	after, err := modulefiles.Executed(normalizedSource{base: today}, dir)
	if err != nil {
		return "", err
	}
	var names []string
	for name := range before {
		names = append(names, name)
	}
	for name := range after {
		if _, ok := before[name]; !ok {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		b, inBefore := before[name]
		a, inAfter := after[name]
		switch {
		case !inBefore:
			return name + ": a file the proven module did not have", nil
		case !inAfter:
			return name + ": a file the proven module had is gone", nil
		case string(a) != string(b):
			return name + ": " + firstDifferentLine(string(b), string(a)), nil
		}
	}
	return "", nil
}

func firstDifferentLine(before, after string) string {
	b, a := strings.Split(before, "\n"), strings.Split(after, "\n")
	for i := 0; i < len(b) || i < len(a); i++ {
		var lb, la string
		if i < len(b) {
			lb = b[i]
		}
		if i < len(a) {
			la = a[i]
		}
		if lb != la {
			return fmt.Sprintf("line %d: the rename makes %q, today reads %q", i+1, lb, la)
		}
	}
	return "the same lines, in a different shape"
}

type reattestReport struct {
	reattested, importsLive, alreadyCurrent int
	live, stale, skipped                    []string
}

// reattestLabelRename re-records, against today's modules, the proofs of
// every kind whose module changed since its proof only by the rename. The
// proof keeps its last live run date and says in its source that it was
// re-attested. A kind whose module changed in any other way, or whose proof
// was already stale, keeps its proof as it is and is listed.
func reattestLabelRename(root, provider, renamePath string, dryRun bool) error {
	all, err := loadLabelKeyRename(renamePath)
	if err != nil {
		return err
	}
	rename := all.forProvider(provider)
	proofs, err := filepath.Glob(filepath.Join(root, "catalog", provider, "*", "e2e", "proof.yaml"))
	if err != nil {
		return err
	}
	today := modulefiles.WorkingTree(root)
	report := reattestReport{}
	date := time.Now().UTC().Format("2006-01-02")
	for _, path := range proofs {
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		kind := filepath.Base(filepath.Dir(filepath.Dir(path)))
		if dirty, err := gitOutput(root, "status", "--porcelain", "--", rel); err != nil || strings.TrimSpace(dirty) != "" {
			report.skipped = append(report.skipped, kind+": its proof has uncommitted edits")
			continue
		}
		commit, err := gitOutput(root, "log", "-1", "--format=%H", "--", rel)
		commit = strings.TrimSpace(commit)
		if err != nil || commit == "" {
			report.skipped = append(report.skipped, kind+": no commit wrote its proof")
			continue
		}
		record, err := profile.LoadKindProof(root, provider, kind)
		if err != nil || record == nil {
			report.skipped = append(report.skipped, fmt.Sprintf("%s: its proof does not load (%v)", kind, err))
			continue
		}
		var engine *proofv1.EngineProof
		for _, e := range record.GetSpec().GetEngines() {
			if e.GetEngine() == shared.IacProvisioner_tofu {
				engine = e
			}
		}
		if engine == nil {
			report.skipped = append(report.skipped, kind+": no OpenTofu proof")
			continue
		}
		dir := "catalog/" + provider + "/" + kind + "/iac/tf"
		proven := modulefiles.AtCommit(root, commit)
		provenDigest, err := modulefiles.TerraformDigest(proven, dir)
		if err != nil {
			report.skipped = append(report.skipped, fmt.Sprintf("%s: reading its module at %s: %v", kind, commit[:10], err))
			continue
		}
		todayDigest, err := modulefiles.TerraformDigest(today, dir)
		if err != nil {
			return fmt.Errorf("%s: %w", kind, err)
		}
		if engine.GetModuleDigest() == todayDigest {
			report.alreadyCurrent++
			continue
		}
		if engine.GetModuleDigest() != provenDigest {
			report.stale = append(report.stale, kind+": its proof was already stale before the rename")
			continue
		}
		difference, err := moduleDifference(proven, today, rename, dir)
		if err != nil {
			return fmt.Errorf("%s: %w", kind, err)
		}
		if difference != "" {
			report.live = append(report.live, kind+": "+difference)
			continue
		}

		// The module changed only by the rename. The import's recipe is
		// re-attested by the same test: the recipe the rename alone makes of
		// the proven one must be today's.
		if imp := engine.GetImport(); imp != nil && imp.GetRecipeDigest() != "" {
			provenRecipe, err := catalogbundle.ImportRecipeDigestFrom(proven, provider, kind)
			if err != nil {
				return fmt.Errorf("%s: %w", kind, err)
			}
			renamedRecipe, err := catalogbundle.ImportRecipeDigestFrom(renamedSource{base: proven, rename: rename}, provider, kind)
			if err != nil {
				return fmt.Errorf("%s: %w", kind, err)
			}
			todayRecipe, err := catalogbundle.ImportRecipeDigest(filepath.Join(root, "catalog"), provider, kind)
			if err != nil {
				return fmt.Errorf("%s: %w", kind, err)
			}
			switch {
			case imp.GetRecipeDigest() != provenRecipe:
				// Already stale before the rename: left as it is.
			case renamedRecipe == todayRecipe:
				imp.RecipeDigest = todayRecipe
			default:
				report.importsLive++
				report.live = append(report.live, kind+": its import recipe changed since its proof, beyond the rename (the module is re-attested; the import needs a live run)")
			}
		}
		engine.ModuleDigest = todayDigest
		engine.Source = fmt.Sprintf("re-attested %s: the module changed only by the label-key rename (planton.ai to planton.dev) since %s; last live run %s",
			date, commit[:10], engine.GetProvenOn())
		report.reattested++
		if !dryRun {
			if err := profile.WriteKindProof(root, provider, kind, record.GetSpec()); err != nil {
				return err
			}
		}
	}
	verb := "re-attested"
	if dryRun {
		verb = "would re-attest"
	}
	fmt.Printf("%s: %s %d proofs; %d already current; %d already stale; %d to run live (%d of them for the import only); %d skipped\n",
		provider, verb, report.reattested, report.alreadyCurrent, len(report.stale), len(report.live), report.importsLive, len(report.skipped))
	for _, line := range report.live {
		fmt.Println("  live:", line)
	}
	for _, line := range report.stale {
		fmt.Println("  stale:", line)
	}
	for _, line := range report.skipped {
		fmt.Println("  skipped:", line)
	}
	return nil
}
