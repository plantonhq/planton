// ocipush pushes a folder to the harness account's private ECR as a
// single-layer zip artifact and publishes where it went for a scenario's
// manifest: a SETUP-phase helper (see planton.dev/e2e-setup-script) for kinds
// that take an OciPackage. It writes PACKAGE_REPOSITORY and PACKAGE_DIGEST to
// the file the setup script's $E2E_SETUP_OUTPUT names, which the manifest reads
// as ${E2E_SETUP:PACKAGE_REPOSITORY} and ${E2E_SETUP:PACKAGE_DIGEST}.
//
//	go run ./e2e/framework/ociregistry/cmd/ocipush --region us-west-2 \
//	  --repository-name planton-oss-e2e/lambda-${E2E_RUN_ID} \
//	  --dir catalog/aws/awslambda/e2e/fixtures/package --output "$E2E_SETUP_OUTPUT"
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/plantonhq/planton/e2e/framework/ociregistry"
)

func main() {
	region := flag.String("region", "", "the ECR registry's Region")
	repositoryName := flag.String("repository-name", "", "the ECR repository to push to (a fixture-owned repository)")
	dir := flag.String("dir", "", "the folder to package as one zip")
	tag := flag.String("tag", "e2e", "the tag to push under")
	output := flag.String("output", "", "the setup output file to append PACKAGE_REPOSITORY and PACKAGE_DIGEST to")
	suffix := flag.String("variable-suffix", "", "appended to both variable names, so one setup script can publish a second package (PACKAGE_DIGEST_V2)")
	flag.Parse()
	if *region == "" || *repositoryName == "" || *dir == "" || *output == "" {
		fmt.Fprintln(os.Stderr, "ocipush: --region, --repository-name, --dir and --output are required")
		os.Exit(2)
	}

	ctx := context.Background()
	repository, err := ociregistry.ECRRepository(ctx, *region, *repositoryName)
	if err != nil {
		fail(err)
	}
	digest, err := ociregistry.PushDir(ctx, repository, *tag, *dir, ociregistry.Keychain(ctx))
	if err != nil {
		fail(err)
	}
	f, err := os.OpenFile(*output, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	if _, err := fmt.Fprintf(f, "PACKAGE_REPOSITORY%[3]s=%[1]s\nPACKAGE_DIGEST%[3]s=%[2]s\n", repository, digest, *suffix); err != nil {
		fail(err)
	}
	fmt.Printf("[setup] pushed %s@%s\n", repository, digest)
}

func fail(err error) {
	fmt.Fprintf(os.Stderr, "ocipush: %v\n", err)
	os.Exit(1)
}
