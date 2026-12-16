package laws

import (
	"slices"
	"sort"
)

// Required returns the class's laws.required list for this release: the active
// laws that apply to class, have a live reader and are read at tier 1 or below,
// sorted by ID. A class-scoped law appears only on the classes it applies to.
func Required(class string) []string {
	return requiredFrom(class, Catalog(), liveReaders)
}

func requiredFrom(class string, catalog []Law, live map[string]bool) []string {
	var out []string
	for _, l := range catalog {
		if l.Active() && slices.Contains(l.Classes, class) && live[l.ID] && l.Tier <= 1 {
			out = append(out, l.ID)
		}
	}
	sort.Strings(out)
	return out
}
