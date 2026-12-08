// Command pulumisdksplit generates a Pulumi provider's Go SDK as one Go
// package per resource, from the provider's own published schema.
//
// Some providers publish every resource in one Pulumi module ("index"), so
// their official Go SDK is a single package. Pulumi's Cloudflare SDK is the
// case that needs this: hundreds of thousands of lines in one compile unit,
// which takes well over 10 GB of memory to compile, and whose init-time type
// registrations keep every type in every binary that imports it. A module
// that creates one DNS record would compile and ship all of it.
//
// This tool keeps the SDK exactly what Pulumi generates and changes only how
// it is packaged:
//
//  1. Every resource gets its own module in a copy of the schema. A type moves
//     to the one resource (or function) that uses it, or to "shared" when
//     several do; a function moves to the resource it reads, or to
//     "functions".
//  2. `pulumi package gen-sdk --language go` generates that schema. Pulumi
//     refuses modules nested under "index", so step 1 renames the tokens'
//     module part.
//  3. Every token and module registration in the generated Go is restored to
//     the provider's real "index" token, so the SDK registers exactly the
//     resource types the provider plugin serves and existing stacks record.
//  4. The schema is also generated whole, the way the official SDK is, and the
//     split SDK must match it: the same tokens, the same module
//     registrations, the same exported names, each in exactly one package.
//     A generation that differs is refused and nothing is written.
//
// Usage (from the directory the generated SDK lives in, see its Makefile):
//
//	pulumisdksplit -schema <schema.json> -import-base <go import path> -out <dir>
//
// `pulumi` must be on PATH; the Makefile that calls this pins its version.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	schemaPath := flag.String("schema", "", "the provider schema, from `pulumi package get-schema <provider>@<version>`")
	importBase := flag.String("import-base", "", "the Go import path of the generated SDK's root package")
	out := flag.String("out", "", "the directory the generated SDK is written to")
	flag.Parse()
	if *schemaPath == "" || *importBase == "" || *out == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*schemaPath, *importBase, *out); err != nil {
		fmt.Fprintln(os.Stderr, "pulumisdksplit:", err)
		os.Exit(1)
	}
}

func run(schemaPath, importBase, out string) error {
	raw, err := os.ReadFile(schemaPath)
	if err != nil {
		return err
	}
	plan, err := planSplit(raw)
	if err != nil {
		return err
	}
	splitSchema, err := plan.splitSchema(raw, importBase)
	if err != nil {
		return err
	}
	wholeSchema, err := withImportBase(raw, importBase)
	if err != nil {
		return err
	}

	work, err := os.MkdirTemp("", "pulumisdksplit-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	splitRoot, err := generate(work, "split", splitSchema, importBase)
	if err != nil {
		return err
	}
	if err := plan.restoreTokens(splitRoot); err != nil {
		return err
	}
	wholeRoot, err := generate(work, "whole", wholeSchema, importBase)
	if err != nil {
		return err
	}
	if err := verify(plan.provider, wholeRoot, splitRoot); err != nil {
		return fmt.Errorf("the split SDK does not match the provider's whole SDK, so nothing was written: %w", err)
	}
	if err := formatTree(splitRoot); err != nil {
		return err
	}
	if err := syncTree(splitRoot, out); err != nil {
		return err
	}
	fmt.Printf("generated %s %s: %d resources and %d functions in %d packages (%d shared types) -> %s\n",
		plan.provider, plan.version, plan.resources, plan.functions, len(plan.packages()), plan.sharedTypes, filepath.Clean(out))
	return nil
}
