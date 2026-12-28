package importmap

// Engine names which column of a provider catalog row a planned resource's
// type is read against: OpenTofu's terraform_type or Pulumi's pulumi_type.
type Engine int

const (
	// EngineTofu reads rows by terraform_type (OpenTofu and Terraform).
	EngineTofu Engine = iota
	// EnginePulumi reads rows by pulumi_type.
	EnginePulumi
)

// A Row is one resource an engine plans to create, as the import plan reads
// it. TofuRow builds one from an OpenTofu address; a Pulumi caller builds one
// from the URN it already parses (its type token and its name).
type Row struct {
	// Address is the OpenTofu address or the Pulumi URN, as the engine wrote it.
	Address string
	// Type is the engine's resource type: "aws_s3_bucket", or the Pulumi type
	// token "aws:s3/bucketV2:BucketV2".
	Type string
	// LogicalName is the OpenTofu resource name (the `this` in
	// `aws_s3_bucket.this`) or the Pulumi resource's name. It selects value
	// declarations scoped by tofu_resource_name.
	LogicalName string
	// AddressKey is the OpenTofu for_each key; empty for a single or counted
	// resource and for Pulumi.
	AddressKey string
	// AddressIndex is the OpenTofu count index, when HasAddressIndex is set.
	AddressIndex    int
	HasAddressIndex bool
}

// TofuRow reads an OpenTofu address into a Row. It reports false for an
// address no import takes: a data source, a module-nested address, and an
// OpenTofu tracker (terraform_data), which holds nothing in the cloud and
// which an import creates on its own before anything plans over it.
func TofuRow(address string) (Row, bool) {
	resourceType, logicalName, instanceKey, ok := ParseTofuAddress(address)
	if !ok || resourceType == "terraform_data" {
		return Row{}, false
	}
	index, hasIndex := ParseTofuAddressIndex(address)
	return Row{
		Address:         address,
		Type:            resourceType,
		LogicalName:     logicalName,
		AddressKey:      instanceKey,
		AddressIndex:    index,
		HasAddressIndex: hasIndex,
	}, true
}
