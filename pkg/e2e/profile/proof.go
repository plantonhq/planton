package profile

import (
	"os"

	"github.com/pkg/errors"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/plantonhq/planton/pkg/protobufyaml"
	proofv1 "github.com/plantonhq/planton/qa/catalogkindproofrecord/v1"
	"github.com/plantonhq/planton/shared"
)

const (
	proofAPIVersion = "qa.planton.dev/v1"
	proofKind       = "CatalogKindProofRecord"
)

// LoadKindProof reads a kind's proof record, strictly: the prover writes it,
// so a field it does not know is a defect, never something to skip. A kind
// with no proof record returns nil and no error.
func LoadKindProof(repoRoot, provider, kindDir string) (*proofv1.CatalogKindProofRecord, error) {
	path, err := KindProofPath(repoRoot, provider, kindDir)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrapf(err, "reading %s", path)
	}
	proof := &proofv1.CatalogKindProofRecord{}
	if err := protobufyaml.LoadYamlBytes(content, proof); err != nil {
		return nil, errors.Wrapf(err, "parsing the proof record %s", path)
	}
	return proof, nil
}

// MarshalKindProof renders a proof record as the YAML the prover writes:
// snake_case field names, the KRM header filled in, fields in schema order.
func MarshalKindProof(kindDir string, spec *proofv1.CatalogKindProofRecordSpec) ([]byte, error) {
	record := &proofv1.CatalogKindProofRecord{
		ApiVersion: proofAPIVersion,
		Kind:       proofKind,
		Metadata:   proofMetadata(kindDir),
		Spec:       spec,
	}
	asJSON, err := protojson.MarshalOptions{UseProtoNames: true}.Marshal(record)
	if err != nil {
		return nil, errors.Wrap(err, "rendering the proof record")
	}
	return protobufyaml.JSONToYAML(asJSON)
}

// WriteKindProof writes a kind's proof record in place.
func WriteKindProof(repoRoot, provider, kindDir string, spec *proofv1.CatalogKindProofRecordSpec) error {
	path, err := KindProofPath(repoRoot, provider, kindDir)
	if err != nil {
		return err
	}
	content, err := MarshalKindProof(kindDir, spec)
	if err != nil {
		return err
	}
	return errors.Wrapf(os.WriteFile(path, content, 0o644), "writing %s", path)
}

func proofMetadata(kindDir string) *shared.CatalogObjectMetadata {
	return &shared.CatalogObjectMetadata{Name: kindDir}
}
