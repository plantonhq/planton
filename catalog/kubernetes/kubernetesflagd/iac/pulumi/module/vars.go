package module

var vars = struct {
	// MaxMetadataNameLength is the NAME BUDGET: the Service is named after
	// the resource, and a Service name is a 63-character DNS label (the
	// suffixed Secret, Role and ServiceMonitor names allow 253). Both
	// engines fail loudly beyond it (Terraform twin: a precondition).
	MaxMetadataNameLength int
}{
	MaxMetadataNameLength: 63,
}
