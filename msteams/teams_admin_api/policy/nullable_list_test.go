package policy_test

import (
	"encoding/json"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

func TestUnitNullableListsPreserveNullAndOwnPointedValues(t *testing.T) {
	t.Parallel()
	entry, empty := "entry", ""
	values := []*string{nil, &entry, &empty, &entry}
	list := policy.NullableStrings(values...)
	entry, empty = "changed", "changed"
	values[0] = &entry
	if raw, err := json.Marshal(list); err != nil || string(raw) != `[null,"entry","","entry"]` {
		t.Fatal("nullable list borrowed input pointers or lost null, empty or duplicate entries")
	}
	if raw, err := json.Marshal(policy.NullableStrings()); err != nil || string(raw) != `[]` {
		t.Fatal("empty nullable list did not clear")
	}
}
