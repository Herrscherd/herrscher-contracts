package contracts

// CurationOf returns the curation the registry's plugins offer, the first one that declares it, and false when none does.
func (r *Registry) CurationOf() (Curation, bool) {
	orchestrators := r.Orchestrators()
	for index := range orchestrators {
		if orchestrators[index].Curation != nil {
			return orchestrators[index].Curation, true
		}
	}
	return nil, false
}

// EnvPrefixes returns the environment prefixes the registered plugins declare in their manifests, in registration order.
func (r *Registry) EnvPrefixes() []string {
	var out []string
	for index := range r.plugins {
		out = append(out, r.plugins[index].Manifest.EnvPrefixes...)
	}
	return out
}
