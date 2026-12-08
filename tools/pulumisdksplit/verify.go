package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// verify holds the split SDK to the provider's whole SDK, generated from the
// same schema the way the official SDK is:
//
//   - the same provider tokens, everywhere they appear (registrations,
//     invokes, aliases, docs), and none left in a split module;
//   - the same resource module registrations;
//   - the same exported names and methods, each in exactly one split package.
//
// Together these say the split SDK is the whole SDK, repackaged: a program
// built on it registers the resource types, invokes the functions and asks
// for the plugin version the official SDK would.
func verify(provider, whole, split string) error {
	var problems []string

	wholeTokens, err := tokens(provider, whole)
	if err != nil {
		return err
	}
	splitTokens, err := tokens(provider, split)
	if err != nil {
		return err
	}
	problems = append(problems, diff("provider tokens", wholeTokens, splitTokens)...)
	for tok := range splitTokens {
		if !strings.HasPrefix(tok, provider+":index/") {
			problems = append(problems, fmt.Sprintf("a split module token is left in the SDK: %s", tok))
		}
	}

	wholeModules, err := moduleRegistrations(whole)
	if err != nil {
		return err
	}
	splitModules, err := moduleRegistrations(split)
	if err != nil {
		return err
	}
	problems = append(problems, diff("module registrations", wholeModules, splitModules)...)

	wholeNames, err := exportedNames(whole)
	if err != nil {
		return err
	}
	splitNames, err := exportedNames(split)
	if err != nil {
		return err
	}
	problems = append(problems, compareNames(wholeNames, splitNames)...)

	if len(problems) > 0 {
		sort.Strings(problems)
		if len(problems) > 20 {
			problems = append(problems[:20], fmt.Sprintf("... and %d more", len(problems)-20))
		}
		return fmt.Errorf("\n  %s", strings.Join(problems, "\n  "))
	}
	return nil
}

// tokens is every provider token in the tree's Go, in code or comments.
func tokens(provider, root string) (map[string]bool, error) {
	re := regexp.MustCompile(regexp.QuoteMeta(provider) + `:[a-z0-9_]+/[A-Za-z0-9_]+:[A-Za-z0-9_]+`)
	out := map[string]bool{}
	err := walkGo(root, func(_ string, src []byte) error {
		for _, m := range re.FindAll(src, -1) {
			out[string(m)] = true
		}
		return nil
	})
	return out, err
}

// moduleRegistrations is every module the tree registers with
// pulumi.RegisterResourceModule.
func moduleRegistrations(root string) (map[string]bool, error) {
	re := regexp.MustCompile(`RegisterResourceModule\(\s*"[^"]+",\s*"([^"]+)"`)
	out := map[string]bool{}
	err := walkGo(root, func(_ string, src []byte) error {
		for _, m := range re.FindAllSubmatch(src, -1) {
			out[string(m[1])] = true
		}
		return nil
	})
	return out, err
}

// exportedNames maps every exported top-level name and method in the tree
// ("NewDnsRecord", "DnsRecordOutput.ZoneId") to the packages (directories
// relative to root, "." for the root) that declare it.
func exportedNames(root string) (map[string][]string, error) {
	out := map[string][]string{}
	fset := token.NewFileSet()
	err := walkGo(root, func(file string, src []byte) error {
		f, err := parser.ParseFile(fset, file, src, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		dir, err := filepath.Rel(root, filepath.Dir(file))
		if err != nil {
			return err
		}
		add := func(name string) {
			out[name] = append(out[name], filepath.ToSlash(dir))
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				if d.Recv != nil && len(d.Recv.List) == 1 {
					// A method of an unexported type (each package's own
					// resource module) is not part of the SDK's surface.
					if recv := receiverName(d.Recv.List[0].Type); ast.IsExported(recv) {
						add(recv + "." + d.Name.Name)
					}
					continue
				}
				add(d.Name.Name)
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() {
							add(s.Name.Name)
						}
					case *ast.ValueSpec:
						for _, n := range s.Names {
							if n.IsExported() {
								add(n.Name)
							}
						}
					}
				}
			}
		}
		return nil
	})
	return out, err
}

func receiverName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return receiverName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return receiverName(t.X)
	}
	return "?"
}

// compareNames holds the split names to the whole SDK's: config and internal
// keep their packages, the whole root package's names are spread over the
// split root and its resource packages, each in exactly one.
func compareNames(whole, split map[string][]string) []string {
	var problems []string
	place := func(pkgs []string) string {
		for _, p := range pkgs {
			if p == "config" || p == "internal" {
				return p
			}
		}
		return "."
	}
	for name, pkgs := range whole {
		want := place(pkgs)
		got, ok := split[name]
		switch {
		case !ok:
			problems = append(problems, fmt.Sprintf("%s (%s) is missing from the split SDK", name, want))
		case want != ".":
			if place(got) != want {
				problems = append(problems, fmt.Sprintf("%s is in %v, not %s", name, got, want))
			}
		case len(got) != 1 && !allSame(got):
			problems = append(problems, fmt.Sprintf("%s is declared in several packages: %v", name, got))
		}
	}
	for name, pkgs := range split {
		if _, ok := whole[name]; !ok {
			problems = append(problems, fmt.Sprintf("%s (%v) is not in the whole SDK", name, pkgs))
		}
	}
	return problems
}

func allSame(pkgs []string) bool {
	for _, p := range pkgs {
		if p != pkgs[0] {
			return false
		}
	}
	return true
}

func diff(what string, want, got map[string]bool) []string {
	var problems []string
	for k := range want {
		if !got[k] {
			problems = append(problems, fmt.Sprintf("%s: %s is missing from the split SDK", what, k))
		}
	}
	for k := range got {
		if !want[k] {
			problems = append(problems, fmt.Sprintf("%s: %s is not in the whole SDK", what, k))
		}
	}
	return problems
}

func walkGo(root string, fn func(string, []byte) error) error {
	return filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(file, ".go") {
			return err
		}
		src, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		return fn(file, src)
	})
}
