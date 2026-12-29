package contracts

func declaredKinds(code Code) (map[string]ArgKind, bool) {
	entry, known := code.row()
	kinds := make(map[string]ArgKind, len(entry.required))
	for _, spec := range entry.required {
		kinds[spec.name] = spec.kind
	}
	return kinds, known
}
