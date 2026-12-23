package domain

import "testing"

func TestAvailability(t *testing.T) {
	var a Availability
	changes := 0
	for _, s := range []string{"UP", "DOWN", "DOWN", "UP", "DOWN", "DOWN", "DOWN", "DOWN", "UP", "UP", "DEGRADED", "DEGRADED", "UP"} {
		if a.Observe(s) {
			changes++
		}
	}
	if changes != 4 || a.Last != "UP" {
		t.Fatalf("changes=%d state=%s", changes, a.Last)
	}
}
