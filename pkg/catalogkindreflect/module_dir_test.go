package catalogkindreflect

import "testing"

func TestModuleDir(t *testing.T) {
	for _, tc := range []struct{ kind, engineDir, want string }{
		{"AwsVpc", "pulumi", "catalog/aws/awsvpc/iac/pulumi"},
		{"AwsVpc", "tf", "catalog/aws/awsvpc/iac/tf"},
		// Enum names may carry underscores; catalog directories never do.
		{"DigitalOceanVpc", "tf", "catalog/digitalocean/digitaloceanvpc/iac/tf"},
	} {
		got, err := ModuleDir(tc.kind, tc.engineDir)
		if err != nil || got != tc.want {
			t.Errorf("ModuleDir(%q, %q) = %q, %v; want %q", tc.kind, tc.engineDir, got, err, tc.want)
		}
	}
	if _, err := ModuleDir("NoSuchKind", "tf"); err == nil {
		t.Fatal("ModuleDir() with an unknown kind must fail instead of composing a directory nothing lists")
	}
}
