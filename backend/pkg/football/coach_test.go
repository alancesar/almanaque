package football

import "testing"

func TestParseCoachRole_RoundTrips(t *testing.T) {
	t.Parallel()

	for _, role := range []CoachRole{Manager, AssistantManager, UnknownCoachRole} {
		if got := ParseCoachRole(role.String()); got != role {
			t.Errorf("ParseCoachRole(%q) = %d, want %d", role.String(), uint(got), uint(role))
		}
	}

	if got := ParseCoachRole("Goalkeeper"); got != UnknownCoachRole {
		t.Errorf("an unknown name parsed as %d, want UnknownCoachRole", uint(got))
	}
}
