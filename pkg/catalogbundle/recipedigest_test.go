package catalogbundle

import (
	"strings"
	"testing"
)

// fakeTree is an in-memory modulefiles.Source.
type fakeTree map[string]string

func (f fakeTree) Tracked(path string) ([]string, error) {
	var out []string
	for p := range f {
		if strings.HasPrefix(p, path+"/") {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f fakeTree) Read(path string) ([]byte, error) {
	content, ok := f[path]
	if !ok {
		return nil, errNotFound
	}
	return []byte(content), nil
}

type notFound struct{}

func (notFound) Error() string { return "not found" }

var errNotFound = notFound{}

const digestCatalog = `apiVersion: iac.planton.dev/v1
kind: ProviderImportCatalog
metadata:
  name: aws
spec:
  resource_types:
    - terraform_type: aws_s3_bucket
      id_format: "{bucket}"
    - terraform_type: aws_sqs_queue
      id_format: "{queue_url}"
`

func digestTree(catalog string) fakeTree {
	return fakeTree{
		"catalog/aws/awss3bucket/iac/import-map.yaml": "apiVersion: iac.planton.dev/v1\nkind: CatalogKindImportMap\n",
		"catalog/aws/awss3bucket/iac/tf/main.tf":      "resource \"aws_s3_bucket\" \"this\" {\n}\n",
		"catalog/aws/aa_import/catalog.yaml":          catalog,
	}
}

func TestAnImportDigestCoversOnlyItsOwnTypesRows(t *testing.T) {
	base, err := ImportRecipeDigestFrom(digestTree(digestCatalog), "aws", "awss3bucket")
	if err != nil || base == "" {
		t.Fatalf("digest %q, %v", base, err)
	}
	otherRow := strings.Replace(digestCatalog, "{queue_url}", "{queue_url}/x", 1)
	if got, _ := ImportRecipeDigestFrom(digestTree(otherRow), "aws", "awss3bucket"); got != base {
		t.Fatal("a row for a type the module does not declare must not move the digest")
	}
	ownRow := strings.Replace(digestCatalog, "\"{bucket}\"", "\"{bucket},{owner?}\"", 1)
	if got, _ := ImportRecipeDigestFrom(digestTree(ownRow), "aws", "awss3bucket"); got == base {
		t.Fatal("a change to the kind's own type's row must move the digest")
	}
	tree := digestTree(digestCatalog)
	tree["catalog/aws/awss3bucket/iac/import-map.yaml"] += "# changed\n"
	if got, _ := ImportRecipeDigestFrom(tree, "aws", "awss3bucket"); got == base {
		t.Fatal("a change to the kind's map must move the digest")
	}
	delete(tree, "catalog/aws/awss3bucket/iac/import-map.yaml")
	if got, _ := ImportRecipeDigestFrom(tree, "aws", "awss3bucket"); got != "" {
		t.Fatal("a kind with no recipe has no digest")
	}
}
