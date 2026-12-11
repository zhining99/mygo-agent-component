// Package catalog lists every free Arc item and the state of its MyArc port.
package catalog

// Regenerate catalog.go after updating registry.json or status.json:
//go:generate go run ../tools/gencatalog -in registry.json -status status.json -out catalog.go
