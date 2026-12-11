// Package blocks implements the free Arc page blocks as MyGo 1.0 views.
//
// Arc's web blocks are pages assembled from CSS and DOM nodes. The Go
// equivalents are functions that build native MyGo elements in the current
// view: callers keep their state in ui.Signal values and pass changing
// values as bindings, so a block is built once and its parts update in
// place. Animated and scroll-driven effects that belong to the browser are
// expressed here with MyGo's layout, animated values and reactive bindings.
package blocks
