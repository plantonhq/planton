package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/plantonhq/planton/pkg/catalogbundle"
	"github.com/plantonhq/planton/pkg/downloads/modulefiles"
)

var recipeDigestLine = regexp.MustCompile(`(?m)^(\s*recipe_digest:\s*)([0-9a-f]{64})\s*$`)

// restampImportDigests rewrites the import recipe digest of every committed
// proof of the provider in the current digest form, computed from the files
// as they stood in the commit that last wrote the proof. A proof whose
// recipe has not changed since then reads verified again; one whose recipe
// changed keeps a digest that reads stale. Proofs with uncommitted edits are
// left alone and listed: commit them first, then restamp.
func restampImportDigests(root, provider string) error {
	proofs, err := filepath.Glob(filepath.Join(root, "catalog", provider, "*", "e2e", "proof.yaml"))
	if err != nil {
		return err
	}
	var changed, same, skipped int
	for _, path := range proofs {
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !recipeDigestLine.Match(content) {
			continue
		}
		if dirty, _ := gitOutput(root, "status", "--porcelain", "--", rel); strings.TrimSpace(dirty) != "" {
			fmt.Printf("  skipped %s: it has uncommitted edits; commit it, then restamp\n", rel)
			skipped++
			continue
		}
		commit, err := gitOutput(root, "log", "-1", "--format=%H", "--", rel)
		if err != nil || strings.TrimSpace(commit) == "" {
			fmt.Printf("  skipped %s: no commit wrote it\n", rel)
			skipped++
			continue
		}
		kind := filepath.Base(filepath.Dir(filepath.Dir(path)))
		digest, err := catalogbundle.ImportRecipeDigestFrom(modulefiles.AtCommit(root, strings.TrimSpace(commit)), provider, kind)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		if digest == "" {
			fmt.Printf("  skipped %s: its commit holds no import recipe\n", rel)
			skipped++
			continue
		}
		updated := recipeDigestLine.ReplaceAll(content, []byte("${1}"+digest))
		if string(updated) == string(content) {
			same++
			continue
		}
		if err := os.WriteFile(path, updated, 0o644); err != nil {
			return err
		}
		changed++
	}
	fmt.Printf("restamped %d %s proofs (%d already current, %d skipped)\n", changed, provider, same, skipped)
	return nil
}

func gitOutput(root string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	return string(out), err
}
