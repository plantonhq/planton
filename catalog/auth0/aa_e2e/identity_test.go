package aa_e2e

import (
	"testing"
	"time"
)

func TestOnlyApplicationsOlderThanAnyLiveLaneAreLeftovers(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	if leftoverClient(now.Add(-time.Hour).Format(time.RFC3339), now) {
		t.Fatal("an hour-old application may belong to a live lane")
	}
	if !leftoverClient(now.Add(-13*time.Hour).Format(time.RFC3339), now) {
		t.Fatal("a 13-hour-old application outlived every lane")
	}
	if leftoverClient("", now) {
		t.Fatal("an application with no creation time is never a leftover")
	}
}
