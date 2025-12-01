package base

// Scope indicates the breadth of a migration operation.
type Scope string

const (
	// ScopeRepo handles a single repository.
	ScopeRepo Scope = "repo"
	// ScopeOrg handles every repository within an organization.
	ScopeOrg Scope = "org"
	// ScopeInstance covers every repository on an installation.
	ScopeInstance Scope = "instance"
)

// Valid reports whether the provided scope is a supported option.
func (s Scope) Valid() bool {
	switch s {
	case ScopeRepo, ScopeOrg, ScopeInstance:
		return true
	default:
		return false
	}
}
