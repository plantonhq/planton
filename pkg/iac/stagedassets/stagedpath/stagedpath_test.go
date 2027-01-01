package stagedpath

import "testing"

const digest = "sha256:9f2c6b0e8d1a4f3e7b5c2a9d8e6f4a1b3c5d7e9f0a2b4c6d8e0f1a3b5c7d9e1f"

func TestPackagePath_NamesTheFileByItsDigest(t *testing.T) {
	want := "./.planton-assets/package-9f2c6b0e8d1a4f3e7b5c2a9d8e6f4a1b3c5d7e9f0a2b4c6d8e0f1a3b5c7d9e1f.zip"
	if got := PackagePath(digest); got != want {
		t.Fatalf("PackagePath = %q, want %q", got, want)
	}
	if !IsPackageFile(PackageFileName(digest)) {
		t.Fatalf("IsPackageFile refuses the name PackageFileName gives")
	}
	if IsPackageFile("index.html") {
		t.Fatalf("IsPackageFile takes a Worker asset for a package")
	}
}
