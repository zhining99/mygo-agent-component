package feedback

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// OnboardingStep is one loosely ordered setup task. OnAction may do the
// work; returning an error keeps the step open and shows the message.
type OnboardingStep struct {
	ID          string
	Title       string
	Description string
	ActionLabel string
	OnAction    func() error
}

// OnboardingChecklistProps describes a getting-started card. Completed and
// Hidden are optional signals; when omitted the component owns that state.
type OnboardingChecklistProps struct {
	Title             string
	DoneTitle         string
	Steps             []OnboardingStep
	Completed         *ui.Signal[[]string]
	Hidden            *ui.Signal[bool]
	OnCompletedChange func([]string)
	OnHiddenChange    func(bool)
}

// OnboardingChecklist adapts Arc's setup card to a MyGo card with a meter
// and checkbox rows. Steps can be checked directly or completed by their
// action, and the card folds into a hidden state that the app can persist
// through the supplied signals and callbacks.
func OnboardingChecklist(p OnboardingChecklistProps) ui.Element {
	completed := p.Completed
	if completed == nil {
		completed = ui.NewSignalFunc[[]string](nil, func(a, b []string) bool {
			if len(a) != len(b) {
				return false
			}
			for i := range a {
				if a[i] != b[i] {
					return false
				}
			}
			return true
		})
	}
	hidden := p.Hidden
	if hidden == nil {
		hidden = ui.NewSignal(false)
	}
	expanded := ui.NewSignal("")
	if len(p.Steps) > 0 {
		expanded.Set(p.Steps[0].ID)
	}
	errorID := ui.NewSignal("")
	errorText := ui.NewSignal("")
	title := p.Title
	if title == "" {
		title = "Get started"
	}
	doneTitle := p.DoneTitle
	if doneTitle == "" {
		doneTitle = "You’re all set"
	}

	doneCount := func() int {
		n := 0
		for _, step := range p.Steps {
			if containsString(completed.Get(), step.ID) {
				n++
			}
		}
		return n
	}
	allDone := func() bool { return len(p.Steps) > 0 && doneCount() == len(p.Steps) }
	write := func(ids []string) {
		completed.Set(ids)
		if p.OnCompletedChange != nil {
			p.OnCompletedChange(copyStrings(ids))
		}
	}
	ordered := func(ids []string) []string {
		out := make([]string, 0, len(ids))
		for _, step := range p.Steps {
			if containsString(ids, step.ID) {
				out = append(out, step.ID)
			}
		}
		return out
	}
	toggle := func(id string) {
		ids := ordered(completed.Peek())
		if containsString(ids, id) {
			kept := make([]string, 0, len(ids)-1)
			for _, old := range ids {
				if old != id {
					kept = append(kept, old)
				}
			}
			write(kept)
			return
		}
		write(append(ids, id))
	}
	finish := func(step OnboardingStep) {
		if step.OnAction != nil {
			if err := step.OnAction(); err != nil {
				errorID.Set(step.ID)
				errorText.Set(err.Error())
				return
			}
		}
		errorID.Set("")
		errorText.Set("")
		if !containsString(completed.Peek(), step.ID) {
			toggle(step.ID)
		}
	}

	card := ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(10)))
	card.Children(func() {
		ui.Row().Style(s.Of(s.Gap(10), s.Align(s.Center))).Children(func() {
			ui.Text(func() string {
				if allDone() {
					return doneTitle
				}
				return title
			}).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.Grow(1))
			myarc.GhostButton(func() string {
				if hidden.Get() {
					return "Show checklist"
				}
				return "Hide checklist"
			}, myarc.ButtonProps{Size: myarc.SizeSM, OnClick: func() {
				next := !hidden.Peek()
				hidden.Set(next)
				if p.OnHiddenChange != nil {
					p.OnHiddenChange(next)
				}
			}})
		})
		ui.Show(func() bool { return !hidden.Get() }, func() {
			ui.Row().Style(s.Of(s.Gap(10), s.Align(s.Center))).Children(func() {
				ui.ProgressBar(func() float64 {
					if len(p.Steps) == 0 {
						return 1
					}
					return float64(doneCount()) / float64(len(p.Steps))
				}).Style(s.Height(6), s.Radius(999))
				ui.Text(func() string {
					return fmtCount(doneCount(), len(p.Steps))
				}).Style(s.FontSize(11), myarc.MutedStyle)
			})
			ui.Show(allDone, func() {
				ui.Text(doneTitle).Style(s.TextColor(s.Palette.Success), s.FontWeight(s.Semibold))
				myarc.GhostButton("Start over", myarc.ButtonProps{Size: myarc.SizeSM, OnClick: func() {
					write(nil)
				}})
			}, func() {
				for _, step := range p.Steps {
					row := ui.Column().Style(s.Of(s.Gap(4)))
					row.Children(func() {
						ui.Row().Style(s.Of(s.Gap(8), s.Align(s.Center))).Children(func() {
							check := ui.ButtonBase().Label(step.Title).Role(ui.RoleCheckBox).
								Checked(func() bool { return containsString(completed.Get(), step.ID) }).
								OnClick(func() { toggle(step.ID) })
							check.Style(s.Of(
								s.Width(24), s.Height(24), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
								s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong), myarc.FocusRing,
								s.When(func() bool { return containsString(completed.Get(), step.ID) },
									s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
							))
							check.Children(func() {
								ui.Text(func() string {
									if containsString(completed.Get(), step.ID) {
										return "✓"
									}
									return ""
								})
							})
							label := ui.ButtonBase().Label("Details for " + step.Title).
								Expanded(func() bool { return expanded.Get() == step.ID }).
								OnClick(func() {
									if expanded.Peek() == step.ID {
										expanded.Set("")
									} else {
										expanded.Set(step.ID)
									}
								})
							label.Style(s.Of(s.Grow(1), s.Gap(6), s.Align(s.Center), myarc.FocusRing))
							label.Children(func() {
								ui.Text(step.Title).Style(s.FontSize(13), s.FontWeight(s.Semibold))
								ui.Text(func() string {
									if expanded.Get() == step.ID {
										return "▾"
									}
									return "▸"
								}).Style(s.TextColor(s.Palette.TextMuted))
							})
						})
						ui.Show(func() bool { return expanded.Get() == step.ID }, func() {
							ui.Column().Style(s.Of(s.Gap(8), s.Padding(0, 0, 4, 32))).Children(func() {
								if step.Description != "" {
									ui.Text(step.Description).Style(s.FontSize(12), myarc.MutedStyle)
								}
								ui.Show(func() bool { return errorID.Get() == step.ID && errorText.Get() != "" }, func() {
									ui.Text(errorText.Get).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
								})
								if step.OnAction != nil || step.ActionLabel != "" {
									name := step.ActionLabel
									if name == "" {
										name = "Start"
									}
									myarc.Button(name, myarc.ButtonProps{Size: myarc.SizeSM, OnClick: func() { finish(step) }})
								} else {
									myarc.GhostButton("Mark done", myarc.ButtonProps{Size: myarc.SizeSM, OnClick: func() { finish(step) }})
								}
							})
						})
					})
				}
			})
		})
	})
	return card
}

func fmtCount(done, total int) string {
	return strconv.Itoa(done) + " of " + strconv.Itoa(total) + " done"
}

// CookieCategory is one optional group of cookies. Required categories
// have no switch and stay on.
type CookieCategory struct {
	ID             string
	Label          string
	Description    string
	Required       bool
	DefaultEnabled bool
}

// CookieConsentLabels holds the copy of the bar and preferences panel.
type CookieConsentLabels struct {
	Message            string
	Customize          string
	AcceptAll          string
	RejectAll          string
	Save               string
	Close              string
	PreferencesTitle   string
	PreferencesSummary string
	Reopen             string
	AlwaysOn           string
}

// CookieConsentProps describes the consent bar. Value is the saved choice;
// a nil map means no choice yet. OnChange is where an app loads optional
// scripts or persists the answer.
type CookieConsentProps struct {
	Categories []CookieCategory
	Value      *ui.Signal[map[string]bool]
	OnChange   func(map[string]bool)
	Labels     CookieConsentLabels
}

// CookieConsent adapts Arc's morphing consent surface to a MyGo overlay:
// the bar, preferences and reopen button are three Show branches on one
// surface, driven by signals. Persistence is left to OnChange/Value rather
// than browser localStorage.
func CookieConsent(p CookieConsentProps) ui.Element {
	categories := p.Categories
	if len(categories) == 0 {
		categories = defaultCookieCategories()
	}
	value := p.Value
	if value == nil {
		value = ui.NewSignalFunc[map[string]bool](nil, nil)
	}
	prefs := ui.NewSignal(false)
	draft := ui.NewSignalFunc[map[string]bool](nil, nil)
	labels := p.Labels
	if labels.Message == "" {
		labels.Message = "We use cookies to keep this workspace working and to understand what helps."
	}
	if labels.Customize == "" {
		labels.Customize = "Customize"
	}
	if labels.AcceptAll == "" {
		labels.AcceptAll = "Accept all"
	}
	if labels.RejectAll == "" {
		labels.RejectAll = "Reject all"
	}
	if labels.Save == "" {
		labels.Save = "Save choices"
	}
	if labels.Close == "" {
		labels.Close = "Close"
	}
	if labels.PreferencesTitle == "" {
		labels.PreferencesTitle = "Cookie preferences"
	}
	if labels.PreferencesSummary == "" {
		labels.PreferencesSummary = "Choose which optional cookies this workspace may use."
	}
	if labels.Reopen == "" {
		labels.Reopen = "Cookie settings"
	}
	if labels.AlwaysOn == "" {
		labels.AlwaysOn = "Always on"
	}

	emit := func(m map[string]bool) {
		value.Set(m)
		if p.OnChange != nil {
			p.OnChange(copyChoices(m))
		}
	}
	choose := func(all bool) {
		m := make(map[string]bool, len(categories))
		for _, cat := range categories {
			m[cat.ID] = all || cat.Required || cat.DefaultEnabled
		}
		emit(m)
		prefs.Set(false)
	}
	decided := func() bool { return value.Get() != nil }
	openPrefs := func() { prefs.Set(true) }
	closePrefs := func() { prefs.Set(false) }

	ui.Watch(prefs.Get, func(open, _ bool) {
		if !open {
			return
		}
		base := value.Peek()
		if len(base) == 0 {
			base = defaultChoices(categories)
		} else {
			base = copyChoices(base)
		}
		draft.Set(base)
	})

	root := ui.Box()
	root.Children(func() {
		ui.Overlay(func() {
			ui.Column().Style(s.Of(
				s.Position(s.Absolute), s.Bottom(16), s.Left(16), s.Right(16),
				s.MarginX(s.AutoMargin), s.MaxWidth(660), s.Gap(10),
			)).Children(func() {
				ui.Show(decided, func() {
					reopen := ui.Row().Style(s.Of(
						s.Padding(7, 12), s.Radius(999), s.Background(s.Palette.Inverse),
						s.TextColor(s.Palette.InverseText), s.AlignSelf(s.End),
					))
					reopen.Children(func() {
						myarc.GhostButton(labels.Reopen, myarc.ButtonProps{Size: myarc.SizeSM, OnClick: openPrefs})
					})
				}, func() {
					bar := ui.Row().Style(s.Of(
						s.Padding(12, 14), s.Radius(10), s.Gap(10), s.Wrap(true), s.Align(s.Center),
						s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
						s.Shadow(s.BoxShadow{Y: 6, Blur: 22, Color: s.RGBA(0, 0, 0, 0.18)}),
					))
					bar.Children(func() {
						ui.Text(labels.Message).Style(s.Grow(1), s.FontSize(13))
						myarc.GhostButton(labels.Customize, myarc.ButtonProps{Size: myarc.SizeSM, OnClick: openPrefs})
						myarc.Button(labels.RejectAll, myarc.ButtonProps{Size: myarc.SizeSM, Variant: myarc.VariantSecondary, OnClick: func() { choose(false) }})
						myarc.SubmitButton(labels.AcceptAll, myarc.ButtonProps{Size: myarc.SizeSM, OnClick: func() { choose(true) }})
					})
				})
				ui.Show(prefs.Get, func() {
					panel := ui.Column().Style(s.Of(
						myarc.CardStyle, s.Gap(10), s.MaxWidth(420),
						s.Enter(s.Opacity(0), s.Y(10)), s.Exit(s.Opacity(0), s.Y(10)), ui.Animate(myarc.PanelTransition()),
					)).Role(ui.RoleDialog).Label(labels.PreferencesTitle)
					panel.Children(func() {
						ui.Text(labels.PreferencesTitle).Style(s.FontSize(15), s.FontWeight(s.Semibold))
						ui.Text(labels.PreferencesSummary).Style(s.FontSize(12), myarc.MutedStyle)
						for _, cat := range categories {
							if cat.Required {
								ui.Row().Style(s.Of(s.Gap(10), s.Align(s.Center))).Children(func() {
									ui.Text(cat.Label).Style(s.Grow(1), s.FontSize(13), s.FontWeight(s.Semibold))
									ui.Text(labels.AlwaysOn).Style(s.FontSize(11), myarc.MutedStyle)
								})
							} else {
								ui.Row().Style(s.Of(s.Gap(10), s.Align(s.Center))).Children(func() {
									sw := ui.ButtonBase().Label(cat.Label).Role(ui.RoleSwitch).
										Checked(func() bool { return draft.Get()[cat.ID] }).
										OnClick(func() {
											next := copyChoices(draft.Peek())
											next[cat.ID] = !next[cat.ID]
											draft.Set(next)
										})
									sw.Style(s.Of(s.Grow(1), s.Gap(8), s.Align(s.Center), myarc.FocusRing))
									sw.Children(func() {
										ui.Text(cat.Label).Style(s.FontSize(13), s.FontWeight(s.Semibold))
										ui.Text(func() string {
											if draft.Get()[cat.ID] {
												return "On"
											}
											return "Off"
										}).Style(s.FontSize(11), myarc.MutedStyle)
									})
								})
							}
							if cat.Description != "" {
								ui.Text(cat.Description).Style(s.FontSize(11), myarc.MutedStyle)
							}
						}
						ui.Row().Style(s.Of(s.Gap(8), s.Justify(s.End), s.Wrap(true))).Children(func() {
							myarc.GhostButton(labels.Close, myarc.ButtonProps{Size: myarc.SizeSM, OnClick: closePrefs})
							myarc.Button(labels.RejectAll, myarc.ButtonProps{Size: myarc.SizeSM, Variant: myarc.VariantSecondary, OnClick: func() { choose(false) }})
							myarc.SubmitButton(labels.Save, myarc.ButtonProps{Size: myarc.SizeSM, OnClick: func() {
								emit(copyChoices(draft.Peek()))
								closePrefs()
							}})
						})
					})
				})
			})
		})
	})
	return root
}

func defaultCookieCategories() []CookieCategory {
	return []CookieCategory{
		{ID: "necessary", Label: "Strictly necessary", Description: "Required for the workspace to work.", Required: true},
		{ID: "preferences", Label: "Preferences", Description: "Remembers your choices.", DefaultEnabled: true},
		{ID: "analytics", Label: "Analytics", Description: "Helps us see what is useful."},
		{ID: "marketing", Label: "Marketing", Description: "Makes messages more relevant."},
	}
}

func defaultChoices(categories []CookieCategory) map[string]bool {
	m := make(map[string]bool, len(categories))
	for _, cat := range categories {
		m[cat.ID] = cat.Required || cat.DefaultEnabled
	}
	return m
}

func copyChoices(m map[string]bool) map[string]bool {
	out := make(map[string]bool, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// Announcement is one message in an AnnouncementBar.
type Announcement struct {
	ID             string
	Message        string
	ActionLabel    string
	OnAction       func()
	CountdownTo    time.Time
	CountdownLabel string
}

// AnnouncementBarProps describes a rotating top banner. Open and Index are
// optional signals; when omitted the bar owns that state.
type AnnouncementBarProps struct {
	Messages       []Announcement
	Open           *ui.Signal[bool]
	Index          *ui.Signal[int]
	Interval       time.Duration
	AutoPlay       func() bool
	Controls       bool
	Dismissible    bool
	Inverted       bool
	Label          string
	OnOpenChange   func(bool)
	OnIndexChange  func(int)
	OnAction       func(int)
	OnCountdownEnd func(int)
}

// AnnouncementBar adapts Arc's rotating banner to a MyGo role=region with
// signal-driven visibility and index. Rotation and countdowns use window
// timers, pausing while the pointer or keyboard focus is in the bar.
func AnnouncementBar(p AnnouncementBarProps) ui.Element {
	open := p.Open
	if open == nil {
		open = ui.NewSignal(true)
	}
	index := p.Index
	if index == nil {
		index = ui.NewSignal(0)
	}
	paused := ui.NewSignal(false)
	hover := ui.NewSignal(false)
	focus := ui.NewSignal(false)
	interval := p.Interval
	if interval <= 0 {
		interval = 6 * time.Second
	}
	autoPlay := p.AutoPlay
	if autoPlay == nil {
		autoPlay = func() bool { return !myarc.Reduced() }
	}
	label := p.Label
	if label == "" {
		label = "Announcements"
	}
	at := clamp(float64(index.Peek()), 0, float64(max(len(p.Messages)-1, 0)))
	remaining := ui.NewSignal(messageRemaining(p.Messages, int(at)))
	ended := false

	ui.Watch(index.Get, func(now, prev int) {
		if now == prev {
			return
		}
		if now < 0 || now >= len(p.Messages) {
			return
		}
		remaining.Set(messageRemaining(p.Messages, now))
		ended = false
	})

	c := ui.Current()
	stopRotation := repeatWhile(c, interval, func() bool {
		if len(p.Messages) < 2 || !open.Get() || paused.Get() || hover.Get() || focus.Get() || !autoPlay() {
			return true
		}
		next := (index.Peek() + 1) % len(p.Messages)
		index.Set(next)
		if p.OnIndexChange != nil {
			p.OnIndexChange(next)
		}
		return true
	})
	ui.OnCleanup(stopRotation)
	stopClock := repeatWhile(c, time.Second, func() bool {
		r := remaining.Peek()
		if r <= 0 || ended {
			return true
		}
		remaining.Set(max(r-time.Second, 0))
		if remaining.Peek() == 0 {
			ended = true
			if p.OnCountdownEnd != nil {
				p.OnCountdownEnd(clampIndex(index.Peek(), len(p.Messages)))
			}
		}
		return true
	})
	ui.OnCleanup(stopClock)

	goTo := func(next int) {
		if len(p.Messages) == 0 {
			return
		}
		next = (next + len(p.Messages)) % len(p.Messages)
		index.Set(next)
		if p.OnIndexChange != nil {
			p.OnIndexChange(next)
		}
	}
	dismiss := func() {
		open.Set(false)
		if p.OnOpenChange != nil {
			p.OnOpenChange(false)
		}
	}

	root := ui.Box()
	root.Children(func() {
		ui.Show(func() bool { return open.Get() && len(p.Messages) > 0 }, func() {
			bar := ui.Row().Role(ui.RoleRegion).Label(label).Style(s.Of(
				s.Padding(8, 16), s.Gap(10), s.Align(s.Center), s.Wrap(true),
				s.When(p.Inverted, myarc.InverseStyle,
					s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)),
				s.Enter(s.Opacity(0), s.Y(-8)), s.Exit(s.Opacity(0), s.Y(-8)), ui.Animate(myarc.PanelTransition()),
			))
			bar.OnHover(func(in bool) { hover.Set(in) })
			bar.Children(func() {
				ui.Box().Style(s.Grow(1))
				for i, message := range p.Messages {
					ui.Show(func() bool { return index.Get() == i }, func() {
						ui.Text(message.Message).Style(s.FontSize(13), s.FontWeight(s.Medium))
						if message.ActionLabel != "" {
							myarc.Button(message.ActionLabel, myarc.ButtonProps{
								Variant: myarc.VariantLink,
								Size:    myarc.SizeSM,
								OnClick: func() {
									if message.OnAction != nil {
										message.OnAction()
									}
									if p.OnAction != nil {
										p.OnAction(i)
									}
								},
							})
						}
						if !message.CountdownTo.IsZero() {
							countdownLabel := message.CountdownLabel
							if countdownLabel == "" {
								countdownLabel = "Ends in"
							}
							ui.Show(func() bool { return remaining.Get() > 0 }, func() {
								ui.Text(func() string { return countdownLabel + " " + formatDuration(remaining.Get()) }).
									Style(s.FontSize(12), myarc.MutedStyle)
							})
						}
					})
				}
				ui.Box().Style(s.Grow(1))
				if p.Controls && len(p.Messages) > 1 {
					iconNav("Previous announcement", func() { goTo(index.Peek() - 1) }, focus)
					iconNav(func() string {
						if paused.Get() {
							return "Resume rotation"
						}
						return "Pause rotation"
					}, func() { paused.Set(!paused.Peek()) }, focus)
					iconNav("Next announcement", func() { goTo(index.Peek() + 1) }, focus)
				}
				if p.Dismissible {
					close := myarc.IconButton("Dismiss announcement", func() { ui.Text("×") },
						myarc.ButtonProps{Size: myarc.SizeSM, Variant: myarc.VariantGhost, OnClick: dismiss})
					close.OnFocus(func(in bool) { focus.Set(in) })
				}
			})
		})
	})
	return root
}

func messageRemaining(messages []Announcement, i int) time.Duration {
	if i < 0 || i >= len(messages) {
		return 0
	}
	return max(messages[i].CountdownTo.Sub(time.Now()), 0)
}

func clampIndex(i, n int) int {
	if n <= 0 {
		return 0
	}
	return int(clamp(float64(i), 0, float64(n-1)))
}
func iconNav[V ui.StringValue](name V, to func(), focus *ui.Signal[bool]) {
	b := myarc.IconButton(name, func() { ui.Text("•") }, myarc.ButtonProps{
		Size: myarc.SizeSM, Variant: myarc.VariantGhost, OnClick: to,
	})
	b.OnFocus(func(in bool) { focus.Set(in) })
}
