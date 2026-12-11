// Package tables implements Arc's data components with MyGo 1.0's retained UI.
// Views run once, state lives in signals and sets, and changing values are
// read in bindings so no view body reads a signal directly.
package tables

import "strings"

// containsFold reports whether sub occurs in s, ignoring case. It is used by
// the tree and JSON viewers' search bindings.
func containsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}
