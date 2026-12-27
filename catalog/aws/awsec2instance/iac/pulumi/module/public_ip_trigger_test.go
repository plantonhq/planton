package module

import (
	"testing"

	awsec2instancev1alpha1 "github.com/plantonhq/planton/catalog/aws/awsec2instance/v1alpha1"
	"google.golang.org/protobuf/proto"
)

// The trigger must never be null, and unset must differ from both explicit
// values, or an edit between them would replace on OpenTofu and do nothing
// on Pulumi.
func TestDeclaredPublicIpIsNeverEmptyAndTellsUnsetApart(t *testing.T) {
	cases := map[string]*awsec2instancev1alpha1.AwsEc2InstanceSpec{
		"unset": {},
		"true":  {AssociatePublicIpAddress: proto.Bool(true)},
		"false": {AssociatePublicIpAddress: proto.Bool(false)},
	}
	for want, spec := range cases {
		if got := declaredPublicIp(spec); got != want {
			t.Errorf("declaredPublicIp(%v) = %q, want %q", spec.AssociatePublicIpAddress, got, want)
		}
	}
}
