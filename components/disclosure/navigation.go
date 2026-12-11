package disclosure

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// Breadcrumb shows where a page sits in a hierarchy. items may be a slice,
// or a function, signal, memo or async giving one; choose is called with
// the index of a crumb that is not the current page.
//
// The last crumb is plain text marked as the current page. Earlier crumbs
// are Arc ghost buttons, so they keep their focus ring and activate with
// Enter or Space. MyGo's own breadcrumbs render types this wrapper does not
// build itself.
func Breadcrumb[V ui.ListValue[string]](items V, choose func(int)) ui.Element {
	el := ui.Row().Style(s.Of(
		s.Align(s.Center), s.Gap(2), s.Padding(4, 6),
		s.Radius(myarc.CornerRadius(myarc.SizeSM)),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)).Role(ui.RoleNavigation).Label("Breadcrumb")
	el.Children(func() {
		switch v := any(items).(type) {
		case []string:
			buildCrumbs(v, choose)
		case func() []string:
			ui.Dynamic(func() { buildCrumbs(v(), choose) })
		case *ui.Signal[[]string]:
			ui.Dynamic(func() { buildCrumbs(v.Get(), choose) })
		case *ui.Memo[[]string]:
			ui.Dynamic(func() { buildCrumbs(v.Get(), choose) })
		default:
			ui.Breadcrumbs(items, choose)
		}
	})
	return el
}

func buildCrumbs(items []string, choose func(int)) {
	for i, name := range items {
		if i > 0 {
			ui.Text("›").Style(s.Of(s.Padding(0, 4), s.TextColor(s.Palette.TextMuted)))
		}
		if i == len(items)-1 {
			ui.Text(name).Style(s.Of(s.FontWeight(s.Semibold), s.NoWrap(true))).
				Role(ui.RoleText).Current(ui.CurrentPage)
			continue
		}
		index := i
		myarc.Button(name, myarc.ButtonProps{
			Variant: myarc.VariantGhost,
			Size:    myarc.SizeSM,
			OnClick: func() {
				if choose != nil {
					choose(index)
				}
			},
		})
	}
}
