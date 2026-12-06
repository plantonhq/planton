package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/plantonhq/planton/pkg/downloads"
)

// ReadStored reads a listing of the stored module blobs: whitespace-separated
// object keys under downloads.ModuleBlobPrefix, as `aws s3api list-objects-v2
// --query 'Contents[].Key' --output text` prints them. It returns the set of
// checksums stored.
func ReadStored(path string) (map[string]bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	stored := map[string]bool{}
	for _, key := range strings.Fields(string(data)) {
		if sum, ok := strings.CutPrefix(key, downloads.ModuleBlobPrefix); ok {
			stored[sum] = true
		}
	}
	return stored, nil
}

// RequireStored refuses a manifest that would name a blob the bucket does not
// hold. A leg records a checksum when it stores the bytes, but a lane rerun
// days later, or a blob collected in between, could leave a recorded checksum
// with nothing behind it; publishing that manifest would ship a release that
// fails at download. The check runs against the bucket itself, never the CDN,
// whose edges keep immutable copies of what the bucket may no longer hold.
func RequireStored(published map[string]map[string]string, stored map[string]bool) error {
	var missing []string
	for dir, artifacts := range published {
		for name, sum := range artifacts {
			if !stored[sum] {
				missing = append(missing, fmt.Sprintf("%s %s (%s%s)", dir, name, downloads.ModuleBlobPrefix, sum))
			}
		}
	}
	if len(missing) == 0 {
		return nil
	}
	sort.Strings(missing)
	return fmt.Errorf("%d recorded artifact(s) are not stored, so no manifest is published; rerun the lane's failed legs:\n  %s",
		len(missing), strings.Join(missing, "\n  "))
}
