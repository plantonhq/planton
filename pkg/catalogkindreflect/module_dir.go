package catalogkindreflect

import (
	"path"
	"strings"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/shared/catalogkind"
)

// ModuleDir is a kind's module directory for one engine, relative to the
// repository root, with forward slashes: catalog/<provider>/<kind>/iac/<engineDir>
// (engineDir is "tf" or "pulumi"). It is also the key a release's module
// manifest lists the module under, so a reader holding only a kind's name
// finds its published checksums through it. An unknown kind fails here,
// plainly, instead of composing a directory nothing lists.
func ModuleDir(kindName, engineDir string) (string, error) {
	kind := KindFromString(kindName)
	if kind == catalogkind.CatalogKind_unspecified {
		return "", errors.Errorf("cannot resolve %q to a catalog kind, so its module directory cannot be located", kindName)
	}
	provider := GetProvider(kind)
	if provider == catalogkind.CatalogProvider_catalog_provider_unspecified {
		return "", errors.Errorf("catalog kind %s names no provider, so its module directory cannot be located", kindName)
	}
	return path.Join("catalog", ProviderDirName(provider), strings.ToLower(kindName), "iac", engineDir), nil
}
