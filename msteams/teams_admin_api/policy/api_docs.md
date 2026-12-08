# Compiled policy request values

`policy.Field[T]` represents omission, explicit null and a bound value. Resource
request structs use `json:",omitzero"`; zero fields omit, Set(false)/Set("") retain
those values, and Null[T]() sends null. Value() distinguishes a value from null;
IsSet/IsNull report binding. Directly serializing an unset field returns
ErrUnsetField. Set copies T; callers retain responsibility for nested mutable data.

`Strings` copies a complete replacement array; nil and empty inputs encode `[]`.
`NullableStrings` also preserves null entries and owns copies of pointed-to values.
A nil `*StringList` property omits the setting. Order, duplicates and empty strings
are preserved. These values serialize caller-supplied arrays without reading or
merging an existing resource.

`Controls` distinguishes bound CRUD Force false/true from omission; resource
serialization emits its native string form. `Assignment` selects exactly one
explicit scope and preserves null/empty names and the tenant Force Boolean.
