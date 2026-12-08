package main

import (
	"bytes"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// generate runs Pulumi's Go generator on schema and returns the directory
// holding the generated root package.
func generate(work, name string, schema []byte, importBase string) (string, error) {
	schemaFile := filepath.Join(work, name+".json")
	if err := os.WriteFile(schemaFile, schema, 0o644); err != nil {
		return "", err
	}
	out := filepath.Join(work, name)
	cmd := exec.Command("pulumi", "package", "gen-sdk", schemaFile, "--language", "go", "--out", out)
	var stderr bytes.Buffer
	cmd.Stdout = &stderr
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("pulumi package gen-sdk (%s schema): %w\n%s", name, err, stderr.String())
	}
	root := filepath.Join(out, "go", path.Base(importBase))
	if _, err := os.Stat(root); err != nil {
		return "", fmt.Errorf("pulumi package gen-sdk wrote no %s package: %w", path.Base(importBase), err)
	}
	return root, nil
}

// restoreTokens puts back the provider's real tokens in the generated Go: the
// split schema moved "cloudflare:index/dnsRecord:DnsRecord" to
// "cloudflare:dnsrecord/dnsRecord:DnsRecord" only to give it a package, and
// the SDK must register, invoke and document the token the provider serves.
// Module registrations ("dnsrecord/dnsRecord") go back to "index/dnsRecord".
func (p *splitPlan) restoreTokens(root string) error {
	alternatives := make([]string, 0)
	for _, pkg := range p.packages() {
		alternatives = append(alternatives, regexp.QuoteMeta(pkg))
	}
	sort.Slice(alternatives, func(i, j int) bool { return len(alternatives[i]) > len(alternatives[j]) })
	pkgs := strings.Join(alternatives, "|")
	tokenRe := regexp.MustCompile(`(^|[^A-Za-z0-9_])` + regexp.QuoteMeta(p.provider) + `:(?:` + pkgs + `)/`)
	moduleRe := regexp.MustCompile(`(?m)^(\s*)"(?:` + pkgs + `)/([A-Za-z0-9_]+)",$`)
	return forEachGoFile(root, func(file string, src []byte) ([]byte, error) {
		src = tokenRe.ReplaceAll(src, []byte("${1}"+p.provider+":index/"))
		src = moduleRe.ReplaceAll(src, []byte(`${1}"index/${2}",`))
		return src, nil
	})
}

// formatTree gofmts every generated file.
func formatTree(root string) error {
	return forEachGoFile(root, func(file string, src []byte) ([]byte, error) {
		out, err := format.Source(src)
		if err != nil {
			return nil, fmt.Errorf("gofmt %s: %w", file, err)
		}
		return out, nil
	})
}

func forEachGoFile(root string, edit func(string, []byte) ([]byte, error)) error {
	return filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(file, ".go") {
			return err
		}
		src, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		out, err := edit(file, src)
		if err != nil {
			return err
		}
		if bytes.Equal(out, src) {
			return nil
		}
		return os.WriteFile(file, out, 0o644)
	})
}

// generatedFile is a file the generator owns in the output directory: Go
// source and the plugin descriptor. The directory's own Makefile, README and
// Bazel files are not.
func generatedFile(name string) bool {
	return strings.HasSuffix(name, ".go") || name == "pulumi-plugin.json"
}

// syncTree makes out's generated files exactly src's: it removes every
// generated file out holds, copies src in, and removes the package
// directories nothing was generated into (with their Bazel files).
func syncTree(src, out string) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	err := filepath.WalkDir(out, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !generatedFile(d.Name()) {
			return err
		}
		return os.Remove(file)
	})
	if err != nil {
		return err
	}
	err = filepath.WalkDir(src, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, file)
		if err != nil {
			return err
		}
		target := filepath.Join(out, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !generatedFile(d.Name()) {
			return nil
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(out)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(src, e.Name())); os.IsNotExist(err) {
			if err := os.RemoveAll(filepath.Join(out, e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}
