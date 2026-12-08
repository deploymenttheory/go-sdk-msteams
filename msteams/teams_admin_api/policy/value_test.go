package policy_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
)

func TestUnitFieldPreservesOmittedNullFalseAndEmpty(t *testing.T) {
	t.Parallel()
	input := struct {
		Omitted policy.Field[bool]   `json:"omitted,omitzero"`
		Null    policy.Field[bool]   `json:"null,omitzero"`
		False   policy.Field[bool]   `json:"false,omitzero"`
		Empty   policy.Field[string] `json:"empty,omitzero"`
	}{Null: policy.Null[bool](), False: policy.Set(false), Empty: policy.Set("")}
	raw, err := json.Marshal(input)
	if err != nil || string(raw) != `{"null":null,"false":false,"empty":""}` {
		t.Fatal("request field presence changed")
	}
	if input.Omitted.IsSet() || input.Null.IsZero() || !input.Null.IsNull() || !input.False.IsSet() {
		t.Fatal("field states changed")
	}
	if value, ok := input.False.Value(); !ok || value {
		t.Fatal("bound false lost")
	}
	if _, ok := input.Null.Value(); ok {
		t.Fatal("null became a value")
	}
	if _, err := json.Marshal(policy.Field[bool]{}); !errors.Is(err, policy.ErrUnsetField) {
		t.Fatal("direct unset field serialized")
	}
	var read struct {
		Known   policy.Field[bool]   `json:"known,omitzero"`
		Missing policy.Field[bool]   `json:"missing,omitzero"`
		Null    policy.Field[string] `json:"null,omitzero"`
	}
	if json.Unmarshal([]byte(`{"known":false,"null":null}`), &read) != nil || !read.Known.IsSet() || read.Missing.IsSet() || !read.Null.IsNull() {
		t.Fatal("field JSON binding changed")
	}
}

func TestUnitStringListsPreserveReplacementAndOwnInputs(t *testing.T) {
	t.Parallel()
	values := []string{"fixture", "fixture", ""}
	list := policy.Strings(values...)
	values[0] = "changed"
	if raw, err := json.Marshal(list); err != nil || string(raw) != `["fixture","fixture",""]` {
		t.Fatal("replacement lost ownership, duplicates or empty strings")
	}
	for _, list := range []*policy.StringList{policy.Strings(), policy.Strings(nil...), {}} {
		if raw, err := json.Marshal(list); err != nil || string(raw) != `[]` {
			t.Fatal("empty list did not serialize as an empty array")
		}
	}
	var input struct {
		List *policy.StringList `json:"list,omitempty"`
	}
	if raw, err := json.Marshal(input); err != nil || string(raw) != `{}` {
		t.Fatal("omitted list became a clear")
	}
}
