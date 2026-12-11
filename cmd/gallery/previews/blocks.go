package previews

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zhining99/mygo-agent-component/blocks"
)

func init() {
	add("blog-grid", previewBlogGrid)
	add("changelog-feed", previewChangelogFeed)
	add("command-palette", previewCommandPalette)
	add("comparison-table", previewComparisonTable)
	add("contact-section", previewContactSection)
	add("cta-section", previewCtaSection)
	add("empty-states", previewEmptyStates)
	add("faq-section", previewFaqSection)
	add("file-upload", previewFileUpload)
	add("hero-section", previewHeroSection)
	add("login-centered", previewLoginCentered)
	add("logo-marquee", previewLogoMarquee)
	add("newsletter-signup", previewNewsletterSignup)
	add("notification-center", previewNotificationCenter)
	add("otp-input", previewOtpInput)
	add("page-header", previewPageHeader)
	add("plan-comparison", previewPlanComparison)
	add("sign-in", previewSignIn)
	add("signup-form", previewSignupForm)
	add("site-footer", previewSiteFooter)
	add("site-header", previewSiteHeader)
	add("stats-band", previewStatsBand)
}

// compact shows a whole block as a small strip. The block keeps its real
// layout and controls; only its paint is scaled, from its top-left corner,
// so even the tall page blocks stay compact.
func compact(scale float32, build func()) {
	ui.Box().Style(s.Of(s.Width(s.Fill), s.Height(88), s.Overflow(s.Clip))).Children(func() {
		ui.Box().Style(s.Of(s.Origin(0, 0), s.Scale(scale))).Children(build)
	})
}

func previewBlogGrid() {
	compact(0.26, func() {
		blocks.BlogGrid(blocks.BlogGridProps{
			Posts: []blocks.Post{
				{ID: "quiet", Title: "Designing for quiet", Excerpt: "Interfaces that respect attention.", Category: "Design", Date: "Dec 2", ReadTime: "4 min", Body: "Small choices make a product feel calm: fewer controls, plainer words and room to think."},
				{ID: "motion", Title: "Motion with a purpose", Excerpt: "Animation that explains a change of state.", Category: "Craft", Date: "Nov 18", ReadTime: "6 min", Body: "Animation is most useful when it shows where something came from and where it went."},
			},
			PageSize: 2,
		})
	})
}

func previewChangelogFeed() {
	compact(0.27, func() {
		blocks.ChangelogFeed(blocks.ChangelogFeedProps{
			Releases: []blocks.Release{
				{Version: "v1.4", Date: "Dec 2026", Tag: "Feature", Title: "Faster search", Body: "Search now indexes every workspace instantly."},
				{Version: "v1.3", Date: "Nov 2026", Tag: "Fix", Title: "Steadier sync", Body: "Conflicts no longer discard local edits."},
			},
		})
	})
}

func previewCommandPalette() {
	open := ui.NewSignal(true)
	ran := ui.NewSignal("Pick a command")
	compact(0.34, func() {
		ui.Text(func() string { return ran.Get() }).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.Accent)))
		blocks.CommandPalette(blocks.CommandPaletteProps{
			Open:  open,
			Query: ui.NewSignal(""),
			Commands: []blocks.Command{
				{Title: "New project", Group: "Workspace", Shortcut: "⌘N", Run: func() { ran.Set("New project") }},
				{Title: "Invite teammate", Group: "People", Shortcut: "⌘I", Run: func() { ran.Set("Invite teammate") }},
				{Title: "Toggle theme", Group: "View", Shortcut: "⌘T", Run: func() { ran.Set("Toggle theme") }},
			},
		})
	})
}

func previewComparisonTable() {
	compact(0.48, func() {
		blocks.ComparisonTable(blocks.ComparisonTableProps{
			OursLabel:   "Arc",
			TheirsLabel: "Others",
			Rows: []blocks.ComparisonRow{
				{Feature: "Offline edits", Ours: "Included", Theirs: "Add-on", Highlight: true},
				{Feature: "History", Ours: "Unlimited", Theirs: "30 days"},
			},
		})
	})
}

func previewContactSection() {
	compact(0.25, func() {
		blocks.ContactSection(blocks.ContactSectionProps{Office: "Remote · UTC+8"})
	})
}

func previewCtaSection() {
	compact(0.65, func() {
		blocks.CtaSection(blocks.CtaSectionProps{
			Mode:         blocks.CTABanner,
			Title:        "Bring your team over",
			Description:  "Start free, no card needed.",
			PrimaryLabel: "Start free",
		})
	})
}

func previewEmptyStates() {
	compact(0.35, func() {
		blocks.EmptyStates(blocks.EmptyStatesProps{
			Scenes: []blocks.EmptyScene{
				{Tab: "Inbox", Title: "Nothing here yet", Description: "New messages will land here.", Action: "Compose"},
				{Tab: "Projects", Title: "No projects yet", Description: "Create one to get started.", Action: "New project"},
			},
		})
	})
}

func previewFaqSection() {
	compact(0.5, func() {
		blocks.FaqSection(blocks.FaqSectionProps{
			Questions: []blocks.FAQ{
				{Topic: "Billing", Question: "Can I change plans later?", Answer: "Yes, changes are prorated on the same day."},
				{Topic: "Account", Question: "How do I invite my team?", Answer: "Open People and send an invite from there."},
			},
		})
	})
}

func previewFileUpload() {
	compact(0.4, func() {
		blocks.FileUpload(blocks.FileUploadProps{
			Accept:   ".png,.pdf",
			MaxBytes: 2 << 20,
		})
	})
}

func previewHeroSection() {
	metric := ui.NewSignal("128")
	compact(0.2, func() {
		blocks.HeroSection(blocks.HeroSectionProps{
			Variant:        blocks.HeroDashboard,
			Eyebrow:        "Workspace 2.0",
			Title:          "Do your best work quietly",
			Description:    "One place for the work that matters.",
			PrimaryLabel:   "Get started",
			SecondaryLabel: "See how",
			Metric:         metric,
			OnPrimary:      func() { metric.Set("129") },
		})
	})
}

func previewLoginCentered() {
	compact(0.22, func() {
		blocks.LoginCentered(blocks.LoginCenteredProps{Step: ui.NewSignal(0)})
	})
}

func previewLogoMarquee() {
	compact(0.78, func() {
		blocks.LogoMarquee(blocks.LogoMarqueeProps{
			Names:  []string{"Northwind", "Acme", "Globex", "Initech"},
			Period: 8 * time.Second,
		})
	})
}

func previewNewsletterSignup() {
	compact(0.3, func() {
		blocks.NewsletterSignup(blocks.NewsletterSignupProps{
			Issues: []blocks.Issue{
				{Number: "24", Title: "Designing for quiet", Date: "Dec 2026"},
				{Number: "23", Title: "Small interfaces", Date: "Nov 2026"},
			},
		})
	})
}

func previewNotificationCenter() {
	compact(0.32, func() {
		blocks.NotificationCenter(blocks.NotificationCenterProps{
			Items: ui.NewSignalFunc([]blocks.Notification{
				{ID: "a", Title: "Review ready", Body: "The December report is ready for review.", Time: "9m", Group: "Reports"},
				{ID: "b", Title: "New comment", Body: "Ada left a note on your draft.", Time: "1h", Group: "Docs"},
			}, nil),
			Filter: ui.NewSignal(0),
		})
	})
}

func previewOtpInput() {
	compact(1, func() {
		blocks.OTPInput(blocks.OTPInputProps{Code: ui.NewSignal(""), Length: 6})
	})
}

func previewPageHeader() {
	compact(0.6, func() {
		blocks.PageHeader(blocks.PageHeaderProps{
			Title:    "Atlas",
			Subtitle: "Project overview and tasks.",
			Tabs: []blocks.HeaderTab{
				{Label: "Overview", Count: 4},
				{Label: "Files", Count: 12},
			},
			Content: func(index int) {
				if index == 0 {
					ui.Text("Everything in one view.").Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted)))
				} else {
					ui.Text("Twelve files are shared.").Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted)))
				}
			},
		})
	})
}

func previewPlanComparison() {
	compact(0.28, func() {
		blocks.PlanComparison(blocks.PlanComparisonProps{
			Plans: []blocks.Plan{
				{Name: "Solo", Price: "$12", YearlyPrice: "$10/mo", Description: "For one focused person.", Features: []string{"3 projects", "Offline edits"}, Featured: true},
				{Name: "Team", Price: "$28", YearlyPrice: "$24/mo", Description: "For a small team.", Features: []string{"Unlimited projects", "Shared history"}},
			},
		})
	})
}

func previewSignIn() {
	compact(0.45, func() {
		blocks.SignIn(blocks.SignInProps{Step: ui.NewSignal(0), Email: ui.NewSignal(""), Code: ui.NewSignal("")})
	})
}

func previewSignupForm() {
	compact(0.2, func() {
		blocks.SignupForm(blocks.SignupFormProps{})
	})
}

func previewSiteFooter() {
	compact(0.27, func() {
		blocks.SiteFooter(blocks.SiteFooterProps{
			Brand:   "Arc",
			Tagline: "A calmer place to work.",
			Columns: []blocks.FooterColumn{
				{Title: "Product", Links: []blocks.FooterLink{{Label: "Features"}, {Label: "Pricing"}}},
				{Title: "Company", Links: []blocks.FooterLink{{Label: "About"}, {Label: "Careers"}}},
			},
		})
	})
}

func previewSiteHeader() {
	compact(0.85, func() {
		blocks.SiteHeader(blocks.SiteHeaderProps{
			Brand: "Arc",
			Links: []blocks.NavLink{
				{Label: "Product"},
				{Label: "Docs"},
				{Label: "Pricing"},
			},
			ActionLabel: "Sign in",
		})
	})
}

func previewStatsBand() {
	compact(0.5, func() {
		blocks.StatsBand(blocks.StatsBandProps{
			Stats: []blocks.Stat{
				{Value: 98, Suffix: "%", Label: "Uptime", Context: "Last 90 days", Spark: []float32{0.4, 0.6, 0.5, 0.8, 0.7}},
				{Value: 12, Suffix: "k", Label: "Teams", Context: "Across 30 countries", Spark: []float32{0.2, 0.35, 0.5, 0.7, 0.9}},
			},
		})
	})
}
