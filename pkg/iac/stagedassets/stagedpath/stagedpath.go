// Package stagedpath names where staged files sit inside an IaC engine's
// working directory. It is the one place those paths are spelled, shared by
// the staging step (the parent package, stagedassets, which writes them) and
// the modules that hand them to a provider (which read them).
//
// It imports nothing from the catalog on purpose: a Pulumi module that reads a
// staged path imports this package alone, so it never compiles the catalog
// that stagedassets links to find what a kind declares.
package stagedpath

import "strings"

// DirName is the folder, inside the engine's working directory, that holds
// every staged file. OpenTofu modules spell it as a literal ("./.planton-assets"),
// which stays equal to ModuleDirectory.
const DirName = ".planton-assets"

// ModuleDirectory is the path a module hands the provider for the staged
// folder: relative to the engine's working directory, so the stored value is
// the same string on every plan and apply.
const ModuleDirectory = "./" + DirName

// packageFilePrefix and packageFileSuffix frame a staged package's file name.
const (
	packageFilePrefix = "package-"
	packageFileSuffix = ".zip"
)

// PackageFileName is the name a staged OCI package takes inside DirName:
// "package-<64 hex>.zip", from its digest ("sha256:<64 hex>"). The digest is in
// the name so a new package is a new path: a provider that republishes only
// when its file argument's string changes (an Azure Function App's
// zip_deploy_file) sees every new package, and an unchanged package plans no
// change.
func PackageFileName(digest string) string {
	return packageFilePrefix + strings.TrimPrefix(digest, "sha256:") + packageFileSuffix
}

// PackagePath is the path a module hands the provider for a staged OCI
// package, relative to the engine's working directory:
// "./.planton-assets/package-<64 hex>.zip". An OpenTofu module computes the same
// string from the spec ("./.planton-assets/package-${trimprefix(digest, "sha256:")}.zip").
func PackagePath(digest string) string {
	return ModuleDirectory + "/" + PackageFileName(digest)
}

// IsPackageFile reports whether a file name in DirName is a staged package, so
// staging can clear the packages an earlier run left there.
func IsPackageFile(name string) bool {
	return strings.HasPrefix(name, packageFilePrefix) && strings.HasSuffix(name, packageFileSuffix)
}
