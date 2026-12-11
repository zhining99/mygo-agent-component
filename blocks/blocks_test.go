package blocks_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/zhining99/mygo-agent-component/blocks"
)

func checkUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if reads := tt.Untracked(); len(reads) > 0 {
		t.Errorf("untracked signal reads: %v", reads)
	}
}

func TestSignupForm(t *testing.T) {
	name, email, password := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	agree, submitted := ui.NewSignal(false), ui.NewSignal(false)
	var gotName, gotEmail string
	tt := ui.NewTester(func() {
		blocks.SignupForm(blocks.SignupFormProps{
			Name: name, Email: email, Password: password, Agree: agree, Submitted: submitted,
			OnSubmit: func(n, e, _ string) { gotName, gotEmail = n, e },
		})
	}, 600, 720)
	t.Cleanup(tt.Close)

	if err := tt.Focus("Full name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Ada Lovelace")
	if err := tt.Focus("Email"); err != nil {
		t.Fatal(err)
	}
	tt.Type("ada@example.com")
	if err := tt.Focus("Password"); err != nil {
		t.Fatal(err)
	}
	tt.Type("long-password-123!")
	if err := tt.Click("I agree to the terms"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Create account"); err != nil {
		t.Fatal(err)
	}
	if !submitted.Peek() || gotName != "Ada Lovelace" || gotEmail != "ada@example.com" {
		t.Fatalf("submitted=%v name=%q email=%q", submitted.Peek(), gotName, gotEmail)
	}
	if !tt.HasText("Your account is ready") {
		t.Errorf("texts = %q, want completion state", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestSignInFlow(t *testing.T) {
	email, code, step := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(0)
	var sent, verified string
	tt := ui.NewTester(func() {
		blocks.SignIn(blocks.SignInProps{
			Email: email, Code: code, Step: step,
			OnSendCode: func(e string) { sent = e },
			OnVerify:   func(c string) { verified = c },
		})
	}, 500, 520)
	t.Cleanup(tt.Close)

	if err := tt.Focus("Email"); err != nil {
		t.Fatal(err)
	}
	tt.Type("reader@example.com")
	if err := tt.Click("Continue"); err != nil {
		t.Fatal(err)
	}
	if step.Peek() != 1 || sent != "reader@example.com" {
		t.Fatalf("step=%d sent=%q", step.Peek(), sent)
	}
	if err := tt.Focus("Verification code"); err != nil {
		t.Fatal(err)
	}
	tt.Type("123456")
	if err := tt.Click("Verify"); err != nil {
		t.Fatal(err)
	}
	if step.Peek() != 2 || verified != "123456" || !tt.HasText("Welcome back") {
		t.Fatalf("step=%d verified=%q texts=%q", step.Peek(), verified, tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestLoginCentered(t *testing.T) {
	step := ui.NewSignal(0)
	passkey := false
	tt := ui.NewTester(func() {
		blocks.LoginCentered(blocks.LoginCenteredProps{
			Step: step, OnPasskey: func() { passkey = true },
		})
	}, 600, 520)
	t.Cleanup(tt.Close)

	if err := tt.Click("Continue with a passkey"); err != nil {
		t.Fatal(err)
	}
	if !passkey || step.Peek() != 2 || !tt.HasText("Enter your code") {
		t.Fatalf("passkey=%v step=%d texts=%q", passkey, step.Peek(), tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestOTPInput(t *testing.T) {
	code := ui.NewSignal("")
	completed := ""
	tt := ui.NewTester(func() {
		blocks.OTPInput(blocks.OTPInputProps{Code: code, OnComplete: func(c string) { completed = c }})
	}, 500, 220)
	t.Cleanup(tt.Close)

	if err := tt.Focus("Verification code"); err != nil {
		t.Fatal(err)
	}
	tt.Type("123456")
	if code.Peek() != "123456" || completed != "123456" {
		t.Fatalf("code=%q completed=%q", code.Peek(), completed)
	}
	checkUntracked(t, tt)
}

func TestLogoMarquee(t *testing.T) {
	paused := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		blocks.LogoMarquee(blocks.LogoMarqueeProps{Names: []string{"Acme", "Globex"}, Paused: paused})
	}, 700, 260)
	t.Cleanup(tt.Close)

	if err := tt.Click("Pause logos"); err != nil {
		t.Fatal(err)
	}
	if !paused.Peek() || !tt.HasText("Play logos") {
		t.Fatalf("paused=%v texts=%q", paused.Peek(), tt.Texts())
	}
	if err := tt.Click("Play logos"); err != nil {
		t.Fatal(err)
	}
	if paused.Peek() {
		t.Error("second press did not resume the marquee")
	}
	checkUntracked(t, tt)
}

func TestPlanComparison(t *testing.T) {
	period, selected := ui.NewSignal(0), ui.NewSignal(-1)
	chosen := -1
	plans := []blocks.Plan{
		{Name: "Starter", Price: "$10", YearlyPrice: "$100", Features: []string{"One project"}},
		{Name: "Pro", Price: "$20", YearlyPrice: "$200", Features: []string{"Unlimited projects"}, Featured: true},
	}
	tt := ui.NewTester(func() {
		blocks.PlanComparison(blocks.PlanComparisonProps{
			Plans: plans, Period: period, Selected: selected,
			OnChoose: func(i int) { chosen = i },
		})
	}, 800, 620)
	t.Cleanup(tt.Close)

	if err := tt.Click("Yearly"); err != nil {
		t.Fatal(err)
	}
	if period.Peek() != 1 || !tt.HasText("$200") {
		t.Fatalf("period=%d texts=%q", period.Peek(), tt.Texts())
	}
	if err := tt.Click("Choose Pro"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 1 || chosen != 1 {
		t.Fatalf("selected=%d chosen=%d", selected.Peek(), chosen)
	}
	checkUntracked(t, tt)
}

func TestCommandPalette(t *testing.T) {
	open, query := ui.NewSignal(true), ui.NewSignal("")
	ran := false
	tt := ui.NewTester(func() {
		blocks.CommandPalette(blocks.CommandPaletteProps{
			Open: open, Query: query,
			Commands: []blocks.Command{
				{Title: "Deploy to staging", Group: "Actions", Shortcut: "⌘D", Run: func() { ran = true }},
				{Title: "Open settings", Group: "Navigate", Shortcut: "⌘,"},
			},
		})
	}, 700, 520)
	t.Cleanup(tt.Close)

	if err := tt.Focus("Search commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("deploy")
	if err := tt.Click("Deploy to staging"); err != nil {
		t.Fatal(err)
	}
	if !ran || open.Peek() {
		t.Fatalf("ran=%v open=%v", ran, open.Peek())
	}
	checkUntracked(t, tt)
}

func TestNotificationCenter(t *testing.T) {
	items := ui.NewSignalFunc([]blocks.Notification{
		{ID: "1", Title: "Build finished", Body: "All checks passed", Time: "now", Group: "CI", Read: false},
		{ID: "2", Title: "New comment", Body: "Ada left a note", Time: "1h", Group: "Team", Read: true},
	}, nil)
	filter := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		blocks.NotificationCenter(blocks.NotificationCenterProps{Items: items, Filter: filter})
	}, 700, 600)
	t.Cleanup(tt.Close)

	if !tt.HasText("Build finished") {
		t.Fatalf("initial rows: %q", tt.Texts())
	}
	if !tt.HasText("1 unread") {
		t.Fatalf("texts = %q, want unread count", tt.Texts())
	}
	if err := tt.Click("Mark all read"); err != nil {
		t.Fatal(err)
	}
	if !items.Peek()[0].Read || !tt.HasText("0 unread") {
		t.Fatalf("items=%+v texts=%q", items.Peek(), tt.Texts())
	}
	if err := tt.Click("Unread"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("All clear") {
		t.Errorf("texts = %q, want empty state", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestFileUpload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	files := ui.NewSignalFunc([]blocks.UploadFile{}, nil)
	removed := ""
	tt := ui.NewTester(func() {
		blocks.FileUpload(blocks.FileUploadProps{Files: files, MaxBytes: 1 << 20, OnRemove: func(n string) { removed = n }})
	}, 700, 620)
	t.Cleanup(tt.Close)

	blocks.AddUploadPaths(files, []string{path}, 1<<20)
	tt.Frame()
	if len(files.Peek()) != 1 || files.Peek()[0].Name != "report.txt" || files.Peek()[0].Progress.Peek() != 1 {
		t.Fatalf("files = %+v", files.Peek())
	}
	if err := tt.Click("Remove report.txt"); err != nil {
		t.Fatal(err)
	}
	if removed != "report.txt" || len(files.Peek()) != 0 {
		t.Fatalf("removed=%q files=%+v", removed, files.Peek())
	}
	blocks.AddUploadPaths(files, []string{path}, 1)
	tt.Frame()
	if files.Peek()[0].Error == "" {
		t.Error("oversized file was accepted without an error")
	}
	checkUntracked(t, tt)
}

func TestChangelogFeed(t *testing.T) {
	filter, open := ui.NewSignal(0), ui.NewSignal(-1)
	releases := []blocks.Release{
		{Version: "2.1.0", Date: "Dec 2026", Title: "Fix sync", Body: "Sync no longer stalls.", Tag: "Fixes"},
		{Version: "2.0.0", Date: "Nov 2026", Title: "Add dark mode", Body: "A new theme.", Tag: "Features"},
	}
	tt := ui.NewTester(func() {
		blocks.ChangelogFeed(blocks.ChangelogFeedProps{Releases: releases, Filter: filter, Open: open})
	}, 700, 620)
	t.Cleanup(tt.Close)

	if err := tt.Click("Fixes"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Fix sync") || tt.HasText("Add dark mode") {
		t.Fatalf("filter did not apply: %q", tt.Texts())
	}
	if err := tt.Click("Fix sync"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Sync no longer stalls.") {
		t.Errorf("texts = %q, want release detail", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestBlogGrid(t *testing.T) {
	filter, page, open := ui.NewSignal(0), ui.NewSignal(0), ui.NewSignal("")
	posts := []blocks.Post{
		{ID: "p1", Title: "Featured story", Excerpt: "Intro", Category: "News", Date: "Dec 1", ReadTime: "2m", Body: "Featured body"},
		{ID: "p2", Title: "Building slowly", Excerpt: "A note", Category: "Engineering", Date: "Nov 1", ReadTime: "4m", Body: "Long form article"},
		{ID: "p3", Title: "Design notes", Excerpt: "Another note", Category: "Design", Date: "Oct 1", ReadTime: "3m", Body: "Design body"},
	}
	tt := ui.NewTester(func() {
		blocks.BlogGrid(blocks.BlogGridProps{Posts: posts, Filter: filter, Page: page, Open: open})
	}, 900, 720)
	t.Cleanup(tt.Close)

	if err := tt.Click("Engineering"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Building slowly") || tt.HasText("Design notes") {
		t.Fatalf("category filter failed: %q", tt.Texts())
	}
	if err := tt.Click("Building slowly"); err != nil {
		t.Fatal(err)
	}
	if open.Peek() != "p2" || !tt.HasText("Long form article") {
		t.Fatalf("open=%q texts=%q", open.Peek(), tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestNewsletterSignup(t *testing.T) {
	email, subscribed := ui.NewSignal(""), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		blocks.NewsletterSignup(blocks.NewsletterSignupProps{Email: email, Subscribed: subscribed})
	}, 900, 420)
	t.Cleanup(tt.Close)

	if err := tt.Focus("Email"); err != nil {
		t.Fatal(err)
	}
	tt.Type("reader@example.com")
	if err := tt.Click("Subscribe"); err != nil {
		t.Fatal(err)
	}
	if !subscribed.Peek() || !tt.HasText("Addressed to reader@example.com") {
		t.Fatalf("subscribed=%v texts=%q", subscribed.Peek(), tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestEmptyStates(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		blocks.EmptyStates(blocks.EmptyStatesProps{Selected: selected})
	}, 700, 400)
	t.Cleanup(tt.Close)

	if err := tt.Click("Search"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 2 || !tt.HasText("No matches found") {
		t.Fatalf("selected=%d texts=%q", selected.Peek(), tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestSiteHeader(t *testing.T) {
	active := ui.NewSignal(0)
	clicked := false
	tt := ui.NewTester(func() {
		blocks.SiteHeader(blocks.SiteHeaderProps{
			Brand: "Arc", Active: active,
			Links: []blocks.NavLink{
				{Label: "Docs", OnClick: func() {}},
				{Label: "Blog", OnClick: func() { clicked = true }},
			},
			ActionLabel: "Sign in",
		})
	}, 900, 300)
	t.Cleanup(tt.Close)

	if err := tt.Click("Blog"); err != nil {
		t.Fatal(err)
	}
	if active.Peek() != 1 || !clicked {
		t.Fatalf("active=%d clicked=%v", active.Peek(), clicked)
	}
	if err := tt.Click("Toggle menu"); err != nil {
		t.Fatal(err)
	}
	checkUntracked(t, tt)
}

func TestSiteFooter(t *testing.T) {
	email, subscribed := ui.NewSignal(""), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		blocks.SiteFooter(blocks.SiteFooterProps{
			Brand: "Arc", Tagline: "Build calmly",
			Columns: []blocks.FooterColumn{{Title: "Product", Links: []blocks.FooterLink{{Label: "Pricing"}}}},
			Email:   email, Subscribed: subscribed,
		})
	}, 900, 420)
	t.Cleanup(tt.Close)

	if err := tt.Focus("Email"); err != nil {
		t.Fatal(err)
	}
	tt.Type("reader@example.com")
	if err := tt.Click("Subscribe"); err != nil {
		t.Fatal(err)
	}
	if !subscribed.Peek() {
		t.Fatal("newsletter subscription did not take")
	}
	checkUntracked(t, tt)
}

func TestPageHeader(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		blocks.PageHeader(blocks.PageHeaderProps{
			Title: "Apollo", Subtitle: "Project overview",
			Tabs:     []blocks.HeaderTab{{Label: "Overview", Count: -1}, {Label: "Issues", Count: 12}},
			Selected: selected,
			Content:  func(i int) { ui.Text("Body " + string(rune('0'+i))) },
		})
	}, 800, 520)
	t.Cleanup(tt.Close)

	if err := tt.Click("Issues  12"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 1 || !tt.HasText("Body 1") {
		t.Fatalf("selected=%d texts=%q", selected.Peek(), tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestHeroSection(t *testing.T) {
	clicked := false
	tt := ui.NewTester(func() {
		blocks.HeroSection(blocks.HeroSectionProps{
			Title: "A calm workspace", PrimaryLabel: "Get started", OnPrimary: func() { clicked = true },
		})
	}, 900, 780)
	t.Cleanup(tt.Close)

	if err := tt.Click("Get started"); err != nil {
		t.Fatal(err)
	}
	if !clicked {
		t.Error("hero action did not run")
	}
	checkUntracked(t, tt)
}

func TestStatsBand(t *testing.T) {
	tt := ui.NewTester(func() {
		blocks.StatsBand(blocks.StatsBandProps{
			Stats: []blocks.Stat{{Value: 1200, Suffix: "+", Label: "Users", Context: "This year", Spark: []float32{0.2, 0.5, 0.9}}},
			Grid:  true,
		})
	}, 700, 320)
	t.Cleanup(tt.Close)

	tt.Advance(2 * time.Second)
	if !tt.HasText("1200+") || !tt.HasText("Users") {
		t.Fatalf("texts = %q, want counted value and label", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestFaqSection(t *testing.T) {
	open, query := ui.NewSignal(-1), ui.NewSignal("")
	questions := []blocks.FAQ{
		{Topic: "Billing", Question: "Can I cancel?", Answer: "Yes, any time."},
		{Topic: "Billing", Question: "How do refunds work?", Answer: "Refunds are automatic."},
	}
	tt := ui.NewTester(func() {
		blocks.FaqSection(blocks.FaqSectionProps{Questions: questions, Mode: blocks.FAQSearch, Open: open, Query: query})
	}, 700, 620)
	t.Cleanup(tt.Close)

	if err := tt.Click("How do refunds work?"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Refunds are automatic.") || !tt.HasText("Can I cancel?") {
		t.Fatalf("texts = %q, want accordion answer", tt.Texts())
	}
	if err := tt.Focus("Search questions"); err != nil {
		t.Fatal(err)
	}
	tt.Type("refund")
	if tt.HasText("Can I cancel?") || !tt.HasText("How do refunds work?") {
		t.Fatalf("search did not filter: %q", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestContactSection(t *testing.T) {
	email, message, topic, sent := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(0), ui.NewSignal(false)
	var gotTopic string
	tt := ui.NewTester(func() {
		blocks.ContactSection(blocks.ContactSectionProps{
			Email: email, Message: message, Topic: topic, Sent: sent, Office: "Berlin",
			OnSend: func(tp, _, _ string) { gotTopic = tp },
		})
	}, 900, 620)
	t.Cleanup(tt.Close)

	if err := tt.Focus("Email"); err != nil {
		t.Fatal(err)
	}
	tt.Type("reader@example.com")
	if err := tt.Focus("Message"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Hello there")
	if err := tt.Click("Send message"); err != nil {
		t.Fatal(err)
	}
	if !sent.Peek() || gotTopic != "General" || !tt.HasText("Thanks — your message is on its way.") {
		t.Fatalf("sent=%v topic=%q texts=%q", sent.Peek(), gotTopic, tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestComparisonTable(t *testing.T) {
	narrow := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		blocks.ComparisonTable(blocks.ComparisonTableProps{
			OursLabel: "Us", TheirsLabel: "Others", Narrow: narrow,
			Rows: []blocks.ComparisonRow{{Feature: "Sync", Ours: "instant", Theirs: "hourly", Highlight: true}},
		})
	}, 700, 400)
	t.Cleanup(tt.Close)

	if !tt.HasText("Us: instant") || !tt.HasText("Others: hourly") {
		t.Fatalf("texts = %q, want stacked phone view", tt.Texts())
	}
	narrow.Set(false)
	tt.Frame()
	if !tt.HasText("Feature") || !tt.HasText("Sync") {
		t.Fatalf("texts = %q, want table view", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestCtaSection(t *testing.T) {
	dismissed, done := ui.NewSignal(false), ui.NewSignal(false)
	clicked := false
	tt := ui.NewTester(func() {
		blocks.CtaSection(blocks.CtaSectionProps{
			Mode: blocks.CTABanner, Title: "Make the switch today", Description: "Start now",
			PrimaryLabel: "Get started", OnPrimary: func() { clicked = true },
			Dismissed: dismissed, SetupDone: done,
		})
	}, 800, 300)
	t.Cleanup(tt.Close)

	if err := tt.Click("Get started"); err != nil {
		t.Fatal(err)
	}
	if !clicked {
		t.Error("banner action did not run")
	}
	if err := tt.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	if !dismissed.Peek() || tt.HasText("Make the switch today") {
		t.Fatalf("dismissed=%v texts=%q", dismissed.Peek(), tt.Texts())
	}
	checkUntracked(t, tt)
}
