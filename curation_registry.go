package contracts

// CurationOf returns the curation the registry's plugins offer, the first one that declares it, and false when none does.
func (r *Registry) CurationOf() (Curation, bool) {
	for _, plugin := range r.Orchestrators() {
		if plugin.Curation != nil {
			return plugin.Curation, true
		}
	}
	return nil, false
}

// EnvPrefixes returns the environment prefixes the registered plugins declare in their manifests, in registration order.
func (r *Registry) EnvPrefixes() []string {
	var out []string
	for _, plugin := range r.plugins {
		out = append(out, plugin.Manifest.EnvPrefixes...)
	}
	return out
}
