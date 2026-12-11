package blocks

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// NavLink is one destination in a site header. URL opens a web address and
// OnClick runs an in-app action; both can be given.
type NavLink struct {
	Label   string
	URL     string
	OnClick func()
}

// SiteHeaderProps configures SiteHeader. Active is the index of the current
// link, Solid switches the bar to its opaque scrolled look and MenuOpen
// controls the compact link sheet.
type SiteHeaderProps struct {
	Brand       string
	Links       []NavLink
	Active      *ui.Signal[int]
	Solid       *ui.Signal[bool]
	MenuOpen    *ui.Signal[bool]
	ActionLabel string
	OnAction    func()
}

// SiteHeader adapts Arc's sticky site header to MyGo's retained layout: the
// bar stays put while Solid and MenuOpen change its surface and reveal the
// compact links, so no scroll listener has to rebuild the view.
func SiteHeader(p SiteHeaderProps) ui.Element {
	if p.Active == nil {
		p.Active = ui.NewSignal(0)
	}
	if p.Solid == nil {
		p.Solid = ui.NewSignal(false)
	}
	if p.MenuOpen == nil {
		p.MenuOpen = ui.NewSignal(false)
	}
	bar := ui.Column().Style(s.Of(
		s.Gap(0), s.Padding(10, 18),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		s.When(func() bool { return p.Solid.Get() },
			s.Background(s.Palette.Surface),
			s.Shadow(s.BoxShadow{Y: 2, Blur: 12, Color: s.RGBA(0, 0, 0, 0.08)}),
		),
	))
	bar.Children(func() {
		ui.Row().Style(s.Of(s.Gap(16), s.Align(s.Center))).Children(func() {
			ui.Text(p.Brand).Style(s.FontSize(17), s.FontWeight(s.Semibold))
			ui.Spacer()
			for i, link := range p.Links {
				idx := i
				item := link
				myarc.Button(item.Label, myarc.ButtonProps{
					Variant: myarc.VariantGhost,
					Size:    myarc.SizeSM,
					OnClick: func() {
						p.Active.Set(idx)
						p.MenuOpen.Set(false)
						if item.OnClick != nil {
							item.OnClick()
						}
					},
				}).Style(s.When(func() bool { return p.Active.Get() == idx },
					s.TextColor(s.Palette.Accent), s.FontWeight(s.Semibold),
				))
			}
			if p.ActionLabel != "" {
				myarc.Button(p.ActionLabel, myarc.ButtonProps{
					Size:    myarc.SizeSM,
					OnClick: p.OnAction,
				})
			}
			myarc.IconButton("Toggle menu", func() { ui.Text("≡").Style(s.FontSize(18)) }, myarc.ButtonProps{
				Variant: myarc.VariantOutline,
				OnClick: func() { p.MenuOpen.Set(!p.MenuOpen.Peek()) },
			})
		})
		ui.Show(p.MenuOpen, func() {
			ui.Column().Style(s.Of(s.Gap(2), s.Padding(8, 0, 0))).Children(func() {
				for _, link := range p.Links {
					item := link
					action(item.Label, func() {
						p.MenuOpen.Set(false)
						if item.OnClick != nil {
							item.OnClick()
						}
					})
				}
			})
		})
	})
	return bar
}

// FooterLink is a link in a footer column.
type FooterLink struct {
	Label   string
	URL     string
	OnClick func()
}

// FooterColumn groups footer links under a heading.
type FooterColumn struct {
	Title string
	Links []FooterLink
}

// SiteFooterProps configures SiteFooter.
type SiteFooterProps struct {
	Brand       string
	Tagline     string
	Columns     []FooterColumn
	Email       *ui.Signal[string]
	Subscribed  *ui.Signal[bool]
	OnSubscribe func(email string)
}

// SiteFooter adapts Arc's link-column footer: links are native buttons or
// safe web links, and the newsletter keeps its own subscription state. The
// oversized wordmark is plain text with a low opacity instead of a CSS
// background image.
func SiteFooter(p SiteFooterProps) ui.Element {
	if p.Email == nil {
		p.Email = ui.NewSignal("")
	}
	if p.Subscribed == nil {
		p.Subscribed = ui.NewSignal(false)
	}
	footer := ui.Column().Style(s.Of(s.Gap(24), s.Padding(36, 24, 12), s.Align(s.Stretch)))
	footer.Children(func() {
		ui.Row().Style(s.Of(s.Gap(32), s.Align(s.Start))).Children(func() {
			ui.Column().Style(s.Of(s.Gap(8), s.Width(220))).Children(func() {
				ui.Text(p.Brand).Style(s.FontSize(18), s.FontWeight(s.Semibold))
				ui.Text(p.Tagline).Style(s.Of(myarc.MutedStyle, s.FontSize(13)))
			})
			for _, col := range p.Columns {
				ui.Column().Style(s.Of(s.Gap(6), s.Grow(1))).Children(func() {
					ui.Text(col.Title).Style(s.FontSize(12), s.FontWeight(s.Semibold))
					for _, link := range col.Links {
						item := link
						if item.URL != "" && ui.SafeToOpen(item.URL) {
							ui.Link(item.Label, item.URL).Style(s.FontSize(13))
						} else {
							action(item.Label, item.OnClick)
						}
					}
				})
			}
			ui.Column().Style(s.Of(s.Gap(8), s.Width(240))).Children(func() {
				ui.Text("Newsletter").Style(s.FontSize(12), s.FontWeight(s.Semibold))
				myarc.Input(p.Email, myarc.InputProps{Label: "Email", Placeholder: "you@example.com", Size: myarc.SizeSM})
				myarc.Button("Subscribe", myarc.ButtonProps{
					Size: myarc.SizeSM,
					Disabled: func() bool {
						return !validEmail(p.Email.Get()) || p.Subscribed.Get()
					},
					OnClick: func() {
						p.Subscribed.Set(true)
						if p.OnSubscribe != nil {
							p.OnSubscribe(p.Email.Peek())
						}
					},
				})
				ui.Show(p.Subscribed, func() {
					ui.Text("You're on the list.").Style(s.Of(s.TextColor(s.Palette.Success), s.FontSize(12)))
				})
			})
		})
		myarc.Separator()
		ui.Column().Style(s.Of(s.Align(s.Center), s.Padding(8, 0, 0))).Children(func() {
			ui.Text(p.Brand).Style(s.Of(s.FontSize(96), s.FontWeight(s.Bold), s.Opacity(0.08)))
		})
	})
	return footer
}

// HeaderTab is a tab on a project page; Count is shown beside its label.
type HeaderTab struct {
	Label string
	Count int
}

// PageHeaderProps configures PageHeader. Content, when set, builds the body
// for the selected tab.
type PageHeaderProps struct {
	Title    string
	Subtitle string
	Tabs     []HeaderTab
	Selected *ui.Signal[int]
	Compact  *ui.Signal[bool]
	Content  func(index int)
}

// PageHeader adapts Arc's folding project header: Compact swaps the full
// title block for a slim bar, and the tab strip binds to Selected. Counts are
// shown as ordinary text because a native tab keeps a stable label width.
func PageHeader(p PageHeaderProps) ui.Element {
	if p.Selected == nil {
		p.Selected = ui.NewSignal(0)
	}
	if p.Compact == nil {
		p.Compact = ui.NewSignal(false)
	}
	labels := make([]string, len(p.Tabs))
	for i, tab := range p.Tabs {
		if tab.Count >= 0 {
			labels[i] = tab.Label + "  " + strconv.Itoa(tab.Count)
		} else {
			labels[i] = tab.Label
		}
	}
	header := ui.Column().Style(s.Of(s.Gap(16), s.Align(s.Stretch), s.Padding(8, 0)))
	header.Children(func() {
		ui.Show(p.Compact,
			func() {
				ui.Row().Style(s.Of(s.Gap(12), s.Align(s.Center))).Children(func() {
					ui.Text(p.Title).Style(s.FontSize(15), s.FontWeight(s.Semibold))
					ui.Spacer()
					if len(labels) > 0 {
						myarc.Tabs(p.Selected, labels...)
					}
				})
			},
			func() {
				ui.Column().Style(s.Of(s.Gap(12), s.Align(s.Start))).Children(func() {
					heading(p.Title, p.Subtitle)
					if len(labels) > 0 {
						myarc.Tabs(p.Selected, labels...)
					}
				})
			},
		)
		if len(labels) > 0 {
			myarc.Separator()
		}
		ui.DynamicOn(p.Selected.Get, func(index int) {
			if p.Content != nil {
				p.Content(index)
			}
		})
	})
	return header
}
