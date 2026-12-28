package runner

import "testing"

func TestUpdateActOfPlan(t *testing.T) {
	cases := []struct {
		name string
		plan string
		want string
	}{
		{"an attribute changed", `{"resource_changes":[{"change":{"actions":["no-op"]}},{"change":{"actions":["update"]}}]}`, UpdateActInPlace},
		{"a feature added a resource", `{"resource_changes":[{"change":{"actions":["no-op"]}},{"change":{"actions":["create"]}}]}`, UpdateActInPlace},
		{"one resource replaced", `{"resource_changes":[{"change":{"actions":["update"]}},{"change":{"actions":["delete","create"]}}]}`, UpdateActReplaced},
		{"create before destroy", `{"resource_changes":[{"change":{"actions":["create","delete"]}}]}`, UpdateActReplaced},
		{"nothing changed", `{"resource_changes":[{"change":{"actions":["no-op"]}},{"change":{"actions":["read"]}}]}`, UpdateActNone},
		{"no resources", `{}`, UpdateActNone},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := updateActOfPlan([]byte(c.plan))
			if err != nil || got != c.want {
				t.Fatalf("updateActOfPlan() = %q, %v; want %q", got, err, c.want)
			}
		})
	}
	if got, err := updateActOfPlan([]byte("not json")); err == nil || got != UpdateActUpdated {
		t.Fatalf("an unreadable plan = %q, %v; want updated with an error", got, err)
	}
}

func TestStrongestUpdateAct(t *testing.T) {
	cases := []struct {
		acts []string
		want string
	}{
		{[]string{UpdateActNone, UpdateActReplaced, UpdateActInPlace}, UpdateActInPlace},
		{[]string{UpdateActNone, UpdateActUpdated}, UpdateActUpdated},
		{[]string{UpdateActNone, UpdateActReplaced}, UpdateActReplaced},
		{[]string{UpdateActNone}, UpdateActNone},
		{[]string{"", UpdateActNone}, UpdateActNone},
		{[]string{""}, ""},
	}
	for _, c := range cases {
		if got := StrongestUpdateAct(c.acts...); got != c.want {
			t.Errorf("StrongestUpdateAct(%v) = %q, want %q", c.acts, got, c.want)
		}
	}
}
