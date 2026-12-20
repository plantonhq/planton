package main

import (
	"sort"
	"strings"

	"github.com/plantonhq/planton/pkg/downloads/modulefiles"
	"github.com/plantonhq/planton/pkg/downloads/modulemanifest"
)

// Module is one platform module a release ships.
type Module struct {
	// Dir is the module directory as the catalog names it, e.g.
	// catalog/aws/awsvpc/iac/tf -- the module manifest's key.
	Dir      string
	Provider string
	Kind     string
	Engine   modulemanifest.Engine
}

// ReleasedModules lists every module a release ships: each git-tracked
// catalog/<provider>/<kind>/iac/{pulumi,tf} directory. Providers whose name
// starts with an underscore (catalog/_test, catalog/_docs, ...) are internal
// and never released. Only tracked files count, so a build or plan left in a
// working tree never adds or changes a module.
func ReleasedModules(root string) ([]Module, error) {
	files, err := modulefiles.WorkingTree(root).Tracked("catalog")
	if err != nil {
		return nil, err
	}
	seen := map[string]Module{}
	for _, f := range files {
		parts := strings.Split(f, "/")
		if len(parts) < 6 || strings.HasPrefix(parts[1], "_") {
			continue
		}
		dir := strings.Join(parts[:5], "/")
		engine, ok := modulemanifest.EngineOfModuleDir(dir)
		if !ok {
			continue
		}
		seen[dir] = Module{Dir: dir, Provider: parts[1], Kind: parts[2], Engine: engine}
	}
	modules := make([]Module, 0, len(seen))
	for _, m := range seen {
		modules = append(modules, m)
	}
	sort.Slice(modules, func(i, j int) bool { return modules[i].Dir < modules[j].Dir })
	return modules, nil
}
