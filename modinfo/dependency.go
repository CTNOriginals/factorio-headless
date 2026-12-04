package modinfo

import "strings"

// EDependencyKind is what a dependency in info.json says about the other mod, given by its prefix.
type EDependencyKind int

const (
	// DependencyRequired has no prefix: the mod cannot run without the other one
	DependencyRequired EDependencyKind = iota
	// DependencyUnordered is "~": required, but it does not change the load order
	DependencyUnordered
	// DependencyOptional is "?"
	DependencyOptional
	// DependencyHiddenOptional is "(?)"
	DependencyHiddenOptional
	// DependencyRecommended is "+"
	DependencyRecommended
	// DependencyIncompatible is "!"
	DependencyIncompatible
)

// dependencyPrefixes are checked in order, so "(?)" comes before "?".
var dependencyPrefixes = []struct {
	prefix string
	kind   EDependencyKind
}{
	{"(?)", DependencyHiddenOptional},
	{"?", DependencyOptional},
	{"+", DependencyRecommended},
	{"!", DependencyIncompatible},
	{"~", DependencyUnordered},
}

// SDependency is one entry of the dependencies in info.json.
type SDependency struct {
	Kind EDependencyKind
	Name string
}

// ParseDependency reads a dependency like "? some-mod >= 1.2.0": an optional prefix, with or without a space after
// it, the mod name, and an optional version requirement. A mod name may contain spaces.
func ParseDependency(text string) SDependency {
	var dependency = SDependency{Kind: DependencyRequired}
	text = strings.TrimSpace(text)

	for _, entry := range dependencyPrefixes {
		if rest, found := strings.CutPrefix(text, entry.prefix); found {
			dependency.Kind = entry.kind
			text = rest
			break
		}
	}

	// NOTE: The name ends where the version requirement starts, at the first <, = or >
	if index := strings.IndexAny(text, "<=>"); index >= 0 {
		text = text[:index]
	}
	dependency.Name = strings.TrimSpace(text)

	return dependency
}

// Required reports whether the mod cannot run without the other one.
func (this SDependency) Required() bool {
	return this.Kind == DependencyRequired || this.Kind == DependencyUnordered
}
