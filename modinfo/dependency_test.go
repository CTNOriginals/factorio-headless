package modinfo

import "testing"

func TestParseDependency(t *testing.T) {
	var cases = map[string]SDependency{
		"base >= 2.1":                        {DependencyRequired, "base"},
		"factorissimo-2-notnotmelon >= 3.12": {DependencyRequired, "factorissimo-2-notnotmelon"},
		"? PersonalTransformer2":             {DependencyOptional, "PersonalTransformer2"},
		"?space-age":                         {DependencyOptional, "space-age"},
		"+ PersonalTransformer2":             {DependencyRecommended, "PersonalTransformer2"},
		"+flib":                              {DependencyRecommended, "flib"},
		"(?) hidden-mod":                     {DependencyHiddenOptional, "hidden-mod"},
		"(?)hidden-mod":                      {DependencyHiddenOptional, "hidden-mod"},
		"! bad-mod":                          {DependencyIncompatible, "bad-mod"},
		"~ unordered > 1.0.0":                {DependencyUnordered, "unordered"},
		"~unordered>1.0.0":                   {DependencyUnordered, "unordered"},
		"  spaced name <= 0.1.0 ":            {DependencyRequired, "spaced name"},
		"Squeak Through":                     {DependencyRequired, "Squeak Through"},
	}

	for text, expected := range cases {
		if got := ParseDependency(text); got != expected {
			t.Errorf("ParseDependency(%q) = %+v, want %+v", text, got, expected)
		}
	}
}

func TestRequired(t *testing.T) {
	var required = map[EDependencyKind]bool{
		DependencyRequired:       true,
		DependencyUnordered:      true,
		DependencyOptional:       false,
		DependencyHiddenOptional: false,
		DependencyRecommended:    false,
		DependencyIncompatible:   false,
	}
	for kind, expected := range required {
		if (SDependency{Kind: kind, Name: "mod"}).Required() != expected {
			t.Errorf("kind %d: Required() is not %v", kind, expected)
		}
	}
}
