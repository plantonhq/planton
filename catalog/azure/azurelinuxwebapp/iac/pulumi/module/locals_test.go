package module

import "testing"

// A plan's id reaches the provider spelled `Microsoft.Web/serverFarms`,
// whatever casing Azure printed it in.
func TestServicePlanID(t *testing.T) {
	const want = "/subscriptions/s/resourceGroups/rg-apps/providers/Microsoft.Web/serverFarms/asp-apps"
	for _, id := range []string{
		"/subscriptions/s/resourceGroups/rg-apps/providers/Microsoft.Web/serverfarms/asp-apps",
		"/subscriptions/s/resourceGroups/rg-apps/providers/Microsoft.Web/serverFarms/asp-apps",
		"/subscriptions/s/resourceGroups/rg-apps/PROVIDERS/MICROSOFT.WEB/SERVERFARMS/asp-apps",
	} {
		if got := servicePlanID(id); got != want {
			t.Errorf("servicePlanID(%q) = %q, want %q", id, got, want)
		}
	}
}
