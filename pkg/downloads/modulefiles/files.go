package modulefiles

import (
	"fmt"
	"path/filepath"
	"strings"
)

// licenseFiles accompany every redistributed module at its archive root
// (Apache-2.0 section 4(d)).
var licenseFiles = []string{"LICENSE", "NOTICE"}

// Executed is what the archive a runner executes ships: the module's tracked
// files except documentation, plus the license files. Markdown is left out so
// editing a module's README never changes the bytes a runner executes, and so
// never moves the module's digest.
func Executed(src Source, dir string) (map[string][]byte, error) {
	return moduleFiles(src, dir, func(rel string) bool {
		return !strings.EqualFold(filepath.Ext(rel), ".md")
	})
}

// Sources is what a module's source archive ships: every tracked file of the
// module, documentation included, plus the license files. Nothing executes
// it, so it plays no part in the module's digest.
func Sources(src Source, dir string) (map[string][]byte, error) {
	return moduleFiles(src, dir, func(string) bool { return true })
}

func moduleFiles(src Source, dir string, keep func(rel string) bool) (map[string][]byte, error) {
	dir = strings.TrimSuffix(filepath.ToSlash(dir), "/")
	tracked, err := src.Tracked(dir)
	if err != nil {
		return nil, err
	}
	if len(tracked) == 0 {
		return nil, fmt.Errorf("%s holds no tracked files", dir)
	}
	entries := map[string][]byte{}
	for _, f := range tracked {
		rel := strings.TrimPrefix(f, dir+"/")
		if !keep(rel) {
			continue
		}
		content, err := src.Read(f)
		if err != nil {
			return nil, err
		}
		entries[rel] = content
	}
	for _, name := range licenseFiles {
		if _, clash := entries[name]; clash {
			return nil, fmt.Errorf("%s has its own %s, which would hide the repository's", dir, name)
		}
		content, err := src.Read(name)
		if err != nil {
			return nil, err
		}
		entries[name] = content
	}
	return entries, nil
}
