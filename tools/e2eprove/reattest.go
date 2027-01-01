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
// dropped. It is the whole of what the label-rename rule forgives; any other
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

// inertChange is a kind of module change that asks the cloud for nothing
// new: re-attesting a proof across it needs no live run. A rule rewrites the
// files of the module its proof ran (and of its provider's import catalog),
// and today's, so that the change alone disappears; a kind whose two trees
// then read the same file for file keeps its proof against today's module.
// A rule may only remove or rewrite constructs that make no call to the
// cloud: anything else would let a proof claim permissions no run held.
type inertChange interface {
	// name is the rule's name, as --reattest takes it.
	name() string
	// says is the change as the re-attested proof's source names it.
	says() string
	// proven rewrites a file of the module the proof ran.
	proven(path, content string) string
	// today rewrites a file of today's module.
	today(path, content string) string
}

// labelRenameChange re-attests across a rename of the identity keys modules
// stamp on what they create: the proven module is renamed, today's is read
// as it is.
type labelRenameChange struct{ rename *labelKeyRename }

func (c labelRenameChange) name() string { return "label-rename" }
func (c labelRenameChange) says() string {
	return "the label-key rename (planton.ai to planton.dev)"
}
func (c labelRenameChange) proven(_, content string) string { return c.rename.apply(content) }
func (c labelRenameChange) today(_, content string) string  { return content }

// commentChange re-attests across a change to a module's comments alone: a
// reworded explanation, a corrected note. OpenTofu reads no comment, so the
// module asks the cloud for exactly what it asked before. It rewrites neither
// tree: the file-by-file comparison already leaves comment-only lines out, so
// any change to a line OpenTofu reads still differs and goes live.
type commentChange struct{}

func (commentChange) name() string { return "comments" }
func (commentChange) says() string {
	return "its comments (OpenTofu reads none)"
}
func (commentChange) proven(_, content string) string { return content }
func (commentChange) today(_, content string) string  { return content }

// deleteWaitChange re-attests across a change to how long OpenTofu waits on
// a resource: a timeouts block, added, removed or retuned, and the import
// catalog's config_only_attributes entry that keeps a re-import from reading
// it as drift. A timeout only bounds OpenTofu's own wait; it sends the cloud
// nothing. Both trees lose every timeouts block, so a block inside a resource
// the proven module did not have still leaves that resource to differ.
type deleteWaitChange struct{}

func (deleteWaitChange) name() string { return "delete-wait" }
func (deleteWaitChange) says() string {
	return "how long OpenTofu waits on a resource (a timeouts block)"
}
func (c deleteWaitChange) proven(path, content string) string { return c.strip(path, content) }
func (c deleteWaitChange) today(path, content string) string  { return c.strip(path, content) }

func (deleteWaitChange) strip(path, content string) string {
	switch {
	case strings.HasSuffix(path, ".tf"):
		return withoutTimeoutsBlocks(content)
	case strings.HasSuffix(path, "/aa_import/catalog.yaml"):
		return withoutTimeoutsConfigOnly(content)
	}
	return content
}

var timeoutsBlockStart = regexp.MustCompile(`(?m)^[ \t]*timeouts[ \t]*\{`)

// withoutTimeoutsBlocks removes every HCL timeouts block, one line or many,
// by matching its braces.
func withoutTimeoutsBlocks(content string) string {
	for {
		loc := timeoutsBlockStart.FindStringIndex(content)
		if loc == nil {
			return content
		}
		depth, end := 0, -1
		for i := loc[1] - 1; i < len(content); i++ {
			switch content[i] {
			case '{':
				depth++
			case '}':
				depth--
			}
			if depth == 0 {
				end = i + 1
				break
			}
		}
		if end < 0 {
			return content
		}
		if end < len(content) && content[end] == '\n' {
			end++
		}
		content = content[:loc[0]] + content[end:]
	}
}

var configOnlyFlow = regexp.MustCompile(`(?m)^([ \t]*config_only_attributes:[ \t]*)\[([^\]\n]*)\]`)
var configOnlyItem = regexp.MustCompile(`(?m)^([ \t]*)-[ \t]*timeouts[ \t]*\n`)

// withoutTimeoutsConfigOnly removes timeouts from every config_only_attributes
// list, flow or block style; a list left empty reads as none.
func withoutTimeoutsConfigOnly(content string) string {
	content = configOnlyFlow.ReplaceAllStringFunc(content, func(line string) string {
		m := configOnlyFlow.FindStringSubmatch(line)
		var kept []string
		for _, item := range strings.Split(m[2], ",") {
			if item = strings.TrimSpace(item); item != "" && item != "timeouts" {
				kept = append(kept, item)
			}
		}
		return m[1] + "[" + strings.Join(kept, ", ") + "]"
	})
	return configOnlyItem.ReplaceAllString(content, "")
}

// inertChanges are the rules --reattest knows, by name. label-rename needs
// its key map, so it is built from --rename-map.
func inertChangeNamed(name, renameMap, provider string) (inertChange, error) {
	switch name {
	case "comments":
		return commentChange{}, nil
	case "delete-wait":
		return deleteWaitChange{}, nil
	case "label-rename":
		if renameMap == "" {
			return nil, fmt.Errorf("--reattest label-rename needs --rename-map, the key map it applies")
		}
		rename, err := loadLabelKeyRename(renameMap)
		if err != nil {
			return nil, err
		}
		return labelRenameChange{rename: rename.forProvider(provider)}, nil
	}
	return nil, fmt.Errorf("no inert change named %q: --reattest takes comments, delete-wait or label-rename", name)
}

// changedSource reads another source with one side of a change applied to
// every file, so a digest computed through it is the digest of that tree
// with the change undone. normalize also collapses whitespace and comments,
// for the file-by-file comparison (a digest reads the file as it is).
type changedSource struct {
	base      modulefiles.Source
	rewrite   func(path, content string) string
	normalize bool
}

func (s changedSource) Tracked(path string) ([]string, error) { return s.base.Tracked(path) }

func (s changedSource) Read(path string) ([]byte, error) {
	content, err := s.base.Read(path)
	if err != nil {
		return nil, err
	}
	changed := s.rewrite(path, string(content))
	if s.normalize {
		changed = normalizeWhitespace(changed)
	}
	return []byte(changed), nil
}

// moduleDifference reports the first difference between the proven module
// and today's, each with the change undone, or "" when there is none.
func moduleDifference(proven, today modulefiles.Source, change inertChange, dir string) (string, error) {
	before, err := modulefiles.Executed(changedSource{base: proven, rewrite: change.proven, normalize: true}, dir)
	if err != nil {
		return "", err
	}
	after, err := modulefiles.Executed(changedSource{base: today, rewrite: change.today, normalize: true}, dir)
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

// firstDifferentLine names the first line the two files disagree on.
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
			return fmt.Sprintf("line %d: the proven module, with the change undone, reads %q; today reads %q", i+1, lb, la)
		}
	}
	return "the same lines, in a different shape"
}

type reattestReport struct {
	reattested, importsLive, alreadyCurrent int
	live, stale, skipped                    []string
}

// reattest re-records, against today's modules, the proofs of every kind
// (of kinds, or of the provider when kinds is empty) whose module changed
// since its proof only by the inert change. The proof keeps its last live run
// date and says in its source that it was re-attested, and by which change.
// A kind whose module changed in any other way, or whose proof was already
// stale, keeps its proof as it is and is listed.
func reattest(root, provider string, change inertChange, kinds []string, dryRun bool) error {
	proofs, err := filepath.Glob(filepath.Join(root, "catalog", provider, "*", "e2e", "proof.yaml"))
	if err != nil {
		return err
	}
	only := map[string]bool{}
	for _, kind := range kinds {
		only[kind] = true
	}
	today := modulefiles.WorkingTree(root)
	report := reattestReport{}
	date := time.Now().UTC().Format("2006-01-02")
	for _, path := range proofs {
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		kind := filepath.Base(filepath.Dir(filepath.Dir(path)))
		if len(only) > 0 && !only[kind] {
			continue
		}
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
		recipeChanged := false
		if imp := engine.GetImport(); imp != nil && imp.GetRecipeDigest() != "" {
			todayRecipe, err := catalogbundle.ImportRecipeDigest(filepath.Join(root, "catalog"), provider, kind)
			if err != nil {
				return fmt.Errorf("%s: %w", kind, err)
			}
			recipeChanged = imp.GetRecipeDigest() != todayRecipe
		}
		if engine.GetModuleDigest() == todayDigest && !recipeChanged {
			report.alreadyCurrent++
			continue
		}
		if engine.GetModuleDigest() != provenDigest {
			report.stale = append(report.stale, kind+": its proof was already stale before the change")
			continue
		}
		difference, err := moduleDifference(proven, today, change, dir)
		if err != nil {
			return fmt.Errorf("%s: %w", kind, err)
		}
		if difference != "" {
			report.live = append(report.live, kind+": "+difference)
			continue
		}

		// The module changed only by the inert change. The import's recipe is
		// re-attested by the same test: undone on both sides, the recipe the
		// proof ran and today's must be the same.
		if imp := engine.GetImport(); imp != nil && imp.GetRecipeDigest() != "" {
			provenRecipe, err := catalogbundle.ImportRecipeDigestFrom(proven, provider, kind)
			if err != nil {
				return fmt.Errorf("%s: %w", kind, err)
			}
			provenUndone, err := catalogbundle.ImportRecipeDigestFrom(changedSource{base: proven, rewrite: change.proven}, provider, kind)
			if err != nil {
				return fmt.Errorf("%s: %w", kind, err)
			}
			todayUndone, err := catalogbundle.ImportRecipeDigestFrom(changedSource{base: today, rewrite: change.today}, provider, kind)
			if err != nil {
				return fmt.Errorf("%s: %w", kind, err)
			}
			todayRecipe, err := catalogbundle.ImportRecipeDigest(filepath.Join(root, "catalog"), provider, kind)
			if err != nil {
				return fmt.Errorf("%s: %w", kind, err)
			}
			switch {
			case imp.GetRecipeDigest() != provenRecipe:
				// Already stale before the change: left as it is.
			case provenUndone == todayUndone:
				imp.RecipeDigest = todayRecipe
			default:
				report.importsLive++
				report.live = append(report.live, kind+": its import recipe changed since its proof, beyond the change (the module is re-attested; the import needs a live run)")
			}
		}
		engine.ModuleDigest = todayDigest
		engine.Source = fmt.Sprintf("re-attested %s: the module changed only by %s since %s; last live run %s",
			date, change.says(), commit[:10], engine.GetProvenOn())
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
	fmt.Printf("%s (%s): %s %d proofs; %d already current; %d already stale; %d to run live (%d of them for the import only); %d skipped\n",
		provider, change.name(), verb, report.reattested, report.alreadyCurrent, len(report.stale), len(report.live), report.importsLive, len(report.skipped))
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
