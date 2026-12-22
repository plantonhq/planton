package protobufyaml

import "testing"

func TestTrimProtoPrefix(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"proto: (line 1:111): invalid value for int32 field n: \"x\"", "invalid value for int32 field n: \"x\""},
		// protobuf-go picks a non-breaking space after "proto:" in some binaries.
		{"proto:\u00a0(line 1:111): invalid value for int32 field n: \"x\"", "invalid value for int32 field n: \"x\""},
		{"proto:\u00a0syntax error (line 1:2): unexpected token", "syntax error (line 1:2): unexpected token"},
		{"already clean", "already clean"},
	} {
		if got := TrimProtoPrefix(tc.in); got != tc.want {
			t.Errorf("TrimProtoPrefix(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
