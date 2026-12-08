package teamsapppermissionpolicy

// NewCatalogApp is a pure local constructor. The pinned setters accept empty,
// whitespace and future non-GUID IDs; Go strings cannot express a null argument.
func NewCatalogApp(id string) *CatalogApp { return &CatalogApp{ID: new(id)} }
func appDTO(v []*CatalogApp) []map[string]*string {
	out := make([]map[string]*string, len(v))
	for i, x := range v {
		if x != nil {
			out[i] = map[string]*string{"Identity": x.Identity, "Id": x.ID}
		}
	}
	return out
}
