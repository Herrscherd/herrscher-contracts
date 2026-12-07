package contracts

// SkillNative is implemented by a backend that discovers and loads skills itself (e.g.
type SkillNative interface {
	NativeSkills() bool
}
