package policy

import (
	"encoding/json"
)

// StringList is an owned full-array request value, including nullable entries.
// Nil/empty input serializes []; omitting the field is distinct from clearing it.
type StringList struct{ values []*string }

func Strings(values ...string) *StringList { return NullableStrings(stringPointers(values)...) }

// NullableStrings preserves null entries and copies each pointed-to value.
func NullableStrings(values ...*string) *StringList {
	return &StringList{values: cloneStringPointers(values)}
}
func (v StringList) MarshalJSON() ([]byte, error) {
	if v.values == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(v.values)
}
func (StringList) String() string     { return "policy string list (redacted)" }
func (v StringList) GoString() string { return v.String() }

func stringPointers(values []string) []*string {
	result := make([]*string, len(values))
	for i, value := range values {
		result[i] = new(value)
	}
	return result
}

func cloneStringPointers(values []*string) []*string {
	result := make([]*string, len(values))
	for i, value := range values {
		if value != nil {
			result[i] = new(*value)
		}
	}
	return result
}

// Controls distinguishes unbound Force from a bound false/true switch for
// compiled CRUD bodies. It does not bypass authentication or authorization.
type Controls struct{ Force *bool }

// UserAssignment, TenantAssignment and GroupAssignment preserve the pinned
// per-scope PolicyName null/empty distinction. Group Rank is a bound Int32;
// backend range and clear semantics remain separately qualified.
type UserAssignment struct {
	Identity   string
	PolicyName *string
}
type TenantAssignment struct {
	PolicyName *string
	Force      bool
}
type GroupAssignment struct {
	ID         string
	PolicyName *string
	Rank       int32
}

// Assignment selects exactly one scope. Its zero/mixed value fails locally,
// corresponding to the compiled Grant's otherwise unhandled Identity set.
type Assignment struct {
	User   *UserAssignment
	Tenant *TenantAssignment
	Group  *GroupAssignment
}
