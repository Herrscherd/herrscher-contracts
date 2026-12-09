package contracts

// EnvPrefixes returns the environment prefixes the registered plugins declare in their manifests, in registration order.
func (r *Registry) EnvPrefixes() []string {
	var out []string
	for index := range r.plugins {
		out = append(out, r.plugins[index].Manifest.EnvPrefixes...)
	}
	return out
}

// MemoryVerbs returns the memory verbs the registered plugins declare, in registration order.
func (r *Registry) MemoryVerbs() []MemoryVerb {
	var out []MemoryVerb
	for index := range r.plugins {
		out = append(out, r.plugins[index].MemoryVerbs...)
	}
	return out
}
