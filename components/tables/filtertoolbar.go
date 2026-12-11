package tables

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// FilterFacet is one named group of choices in a FilterToolbar. Every value
// becomes a toggle chip; several values of a facet may be active at once.
type FilterFacet struct {
	Name   string
	Values []string
}

// FilterToolbarProps configures a FilterToolbar. Query holds the search text,
// Active holds the chosen "facet=value" tokens, and ResultCount is an optional
// binding for a count such as "8 of 24". Missing signals are owned by the
// toolbar; pass your own to observe or reset the filters.
type FilterToolbarProps struct {
	Query       *ui.Signal[string]
	Active      *ui.Set[string]
	Facets      []FilterFacet
	Placeholder string
	ResultCount func() string
}

// FilterToken is the key a facet's chosen value holds in Active.
func FilterToken(facet, value string) string { return facet + "=" + value }

// HasFilter returns a binding that follows whether a facet's value is active.
// It is meant for the list or table the toolbar filters.
func HasFilter(active *ui.Set[string], facet, value string) func() bool {
	if active == nil {
		return func() bool { return false }
	}
	return func() bool { return active.Has(FilterToken(facet, value)) }
}

// FilterToolbar keeps search, facet chips and a reset action beside a
// collection. Arc's toolbar is a row of popovers; MyGo has no filter popover
// primitive, so the facets are accessible toggle buttons held in a shared set
// of strings. A click changes the set, and styles and the reset action follow
// it through bindings, leaving the view to run only once.
func FilterToolbar(p FilterToolbarProps) ui.Element {
	query := p.Query
	if query == nil {
		query = ui.NewSignal("")
	}
	active := p.Active
	if active == nil {
		active = ui.NewSet[string]()
	}
	placeholder := p.Placeholder
	if placeholder == "" {
		placeholder = "Search"
	}
	el := ui.Column().Style(s.Of(s.Gap(8), s.MinWidth(240)))
	el.Children(func() {
		ui.Row().Style(s.Of(s.Gap(8), s.Align(s.Center))).Children(func() {
			myarc.SearchField(query, myarc.InputProps{Label: "Filter", Placeholder: placeholder})
			ui.Show(func() bool {
				return strings.TrimSpace(query.Get()) != "" || active.Len() > 0
			}, func() {
				myarc.GhostButton("Clear all", myarc.ButtonProps{
					Size: myarc.SizeSM,
					OnClick: func() {
						query.Set("")
						active.Clear()
					},
				})
			})
			if p.ResultCount != nil {
				ui.Text(p.ResultCount).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(12))
			}
		})
		ui.For(p.Facets, func(f FilterFacet) string { return f.Name }, func(f FilterFacet) {
			ui.Row().Style(s.Of(s.Gap(6), s.Align(s.Center))).Children(func() {
				ui.Text(f.Name+":").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				ui.For(f.Values, func(v string) string { return v }, func(v string) {
					token := FilterToken(f.Name, v)
					ui.ButtonBase().Label(v).Style(s.Of(
						myarc.ControlStyle(myarc.VariantOutline, myarc.SizeSM),
						s.When(func() bool { return active.Has(token) },
							s.Background(s.Palette.Accent),
							s.TextColor(s.Palette.AccentText),
							s.BorderColor(s.Palette.Accent),
						),
					)).OnClick(func() { active.Toggle(token) })
				})
			})
		})
	})
	return el
}
