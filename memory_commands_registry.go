package contracts

// EnvPrefixes returns the environment prefixes the registered plugins declare in their manifests, in registration order.
func (r *Registry) EnvPrefixes() []string {
	var out []string
	for index := range r.plugins {
		out = append(out, r.plugins[index].Manifest.EnvPrefixes...)
	}
	return out
}

// MemoryCommands returns the memory command factories the registered plugins declare, in registration order.
func (r *Registry) MemoryCommands() []MemoryCommands {
	var out []MemoryCommands
	for index := range r.plugins {
		if r.plugins[index].MemoryCommands != nil {
			out = append(out, r.plugins[index].MemoryCommands)
		}
	}
	return out
}
