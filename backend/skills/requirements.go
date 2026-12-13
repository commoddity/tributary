package skills

// ShippedRequirements is the requirement each embedded method declares, keyed by
// method name. It parses the embedded files on each call, which is in-memory and
// small; a caller that also loads operator directories passes its own map instead.
func ShippedRequirements() map[string]Requirements {
	out := map[string]Requirements{}
	catalog, err := Load(nil)
	if err != nil {
		return out
	}
	for _, summary := range catalog.List() {
		method, gerr := catalog.Get(summary.Name)
		if gerr != nil || method.Requires.Empty() {
			continue
		}
		out[summary.Name] = method.Requires
	}
	return out
}
