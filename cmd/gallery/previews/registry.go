// Package previews holds compact live demos for every Arc Free item shown in
// the native gallery. A preview makes elements into the current parent, like a
// view, and owns any signals it needs.
package previews

import "sort"

var makers = map[string]func(){}

func add(name string, fn func()) {
	makers[name] = fn
}

// Make returns the preview for name, or nil when none is registered.
func Make(name string) func() {
	return makers[name]
}

// Names lists every registered preview name.
func Names() []string {
	out := make([]string, 0, len(makers))
	for name := range makers {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
