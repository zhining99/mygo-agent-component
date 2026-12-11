package blocks

import (
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// LogoMarqueeProps configures LogoMarquee. Paused can be changed by the
// caller or by the block's own pause button.
type LogoMarqueeProps struct {
	Names  []string
	Paused *ui.Signal[bool]
	Period time.Duration
}

// LogoMarquee adapts Arc's moving brand row to MyGo's animated style values:
// the track shifts with a looping value and the pause button stops and
// resumes it without rebuilding the marks.
func LogoMarquee(p LogoMarqueeProps) ui.Element {
	if p.Paused == nil {
		p.Paused = ui.NewSignal(false)
	}
	names := p.Names
	if len(names) == 0 {
		names = []string{"Northwind", "Acme", "Globex", "Initech", "Umbrella"}
	}
	period := p.Period
	if period <= 0 {
		period = 12 * time.Second
	}
	frames := []ui.Keyframe{{Value: 0}, {At: period, Value: 1, Ease: ui.Linear}}
	phase := ui.Loop(period, ui.Linear)
	ui.Watch(p.Paused.Get, func(paused, _ bool) {
		if paused {
			phase.Stop()
		} else {
			phase.Play(frames, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		}
	})

	wrap := ui.Column().Style(s.Of(s.Gap(10), s.Align(s.Stretch), s.Padding(12, 0)))
	wrap.Children(func() {
		span := float32(len(names)) * 132
		track := ui.Row().Style(s.Of(
			s.Gap(24), s.NoShrink(true),
			s.X(func() float32 { return -phase.Get() * span }),
		))
		track.Children(func() {
			for range 2 {
				for _, name := range names {
					ui.Box().Style(s.Of(
						s.Padding(8, 16), s.Radius(8), s.BorderWidth(1),
						s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface),
					)).Children(func() {
						ui.Text(name).Style(s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted)))
					})
				}
			}
		})
		ui.Row().Style(s.Padding(0, 12)).Children(func() {
			myarc.Button(func() string {
				if p.Paused.Get() {
					return "Play logos"
				}
				return "Pause logos"
			}, myarc.ButtonProps{
				Size:    myarc.SizeSM,
				Variant: myarc.VariantOutline,
				OnClick: func() { p.Paused.Set(!p.Paused.Peek()) },
			})
			ui.Spacer()
			ui.Text("Trusted by teams that ship").Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
		})
	})
	return wrap
}

// HeroVariant selects the visual behind a hero's copy.
type HeroVariant uint8

const (
	HeroDashboard HeroVariant = iota
	HeroWorkflow
	HeroEditorial
)

// HeroSectionProps configures HeroSection.
type HeroSectionProps struct {
	Variant        HeroVariant
	Eyebrow        string
	Title          string
	Description    string
	PrimaryLabel   string
	SecondaryLabel string
	Metric         *ui.Signal[string]
	OnPrimary      func()
	OnSecondary    func()
}

// HeroSection adapts Arc's three full-screen heroes to native elements: a
// miniature dashboard, a routed workflow and an editorial type treatment.
// The browser's drifting background becomes a set of quiet overlapping
// panels; the content and actions are real MyGo elements.
func HeroSection(p HeroSectionProps) ui.Element {
	if p.Eyebrow == "" {
		p.Eyebrow = "Introducing the workspace"
	}
	if p.Title == "" {
		p.Title = "A calmer place to do your best work"
	}
	if p.Description == "" {
		p.Description = "Bring the tools, people and decisions together in one focused surface."
	}
	if p.PrimaryLabel == "" {
		p.PrimaryLabel = "Get started"
	}
	hero := ui.Column().Style(s.Of(s.Gap(28), s.Padding(56, 32), s.Align(s.Center), s.Background(s.Palette.Background)))
	hero.Children(func() {
		ui.Column().Style(s.Of(s.Gap(14), s.Align(s.Center), s.MaxWidth(620))).Children(func() {
			eyebrow(p.Eyebrow)
			ui.Text(p.Title).Style(s.Of(s.FontSize(42), s.FontWeight(s.Bold), s.Align(s.Center)))
			ui.Text(p.Description).Style(s.Of(myarc.MutedStyle, s.FontSize(15), s.Align(s.Center)))
			ui.Row().Style(s.Of(s.Gap(10), s.Align(s.Center))).Children(func() {
				myarc.Button(p.PrimaryLabel, myarc.ButtonProps{
					Size:    myarc.SizeLG,
					OnClick: p.OnPrimary,
				})
				if p.SecondaryLabel != "" {
					myarc.Button(p.SecondaryLabel, myarc.ButtonProps{
						Variant: myarc.VariantOutline,
						Size:    myarc.SizeLG,
						OnClick: p.OnSecondary,
					})
				}
			})
		})
		switch p.Variant {
		case HeroWorkflow:
			ui.Row().Style(s.Of(s.Gap(8), s.Align(s.Center), s.Padding(20))).Children(func() {
				for i, node := range []string{"Event", "Route", "Review", "Ship"} {
					if i > 0 {
						ui.Text("→").Style(s.TextColor(s.Palette.TextMuted))
					}
					ui.Box().Style(s.Of(s.Padding(14), s.Radius(10), s.Background(s.Palette.Surface),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border))).Children(func() {
						ui.Text(node).Style(s.FontWeight(s.Semibold))
					})
				}
			})
		case HeroEditorial:
			ui.Column().Style(s.Of(s.Gap(8), s.Align(s.Center), s.Padding(24))).Children(func() {
				ui.Text("“").Style(s.Of(s.FontSize(64), s.TextColor(s.Palette.Accent), s.LineHeight(0.8)))
				ui.Text("One workspace. No busywork.").Style(s.Of(s.FontSize(26), s.FontWeight(s.Semibold), s.Align(s.Center)))
			})
		default:
			panel := ui.Row().Style(s.Of(s.Gap(12), s.Padding(20), s.Align(s.Start)))
			panel.Children(func() {
				for i, card := range []struct {
					title string
					value string
					bar   float32
				}{
					{"Active", "128", 0.8},
					{"Completed", "2,431", 0.55},
					{"Latency", "42ms", 0.35},
				} {
					ui.Column().Style(s.Of(s.Gap(8), s.Padding(14), s.Width(130), s.Radius(10),
						s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))).Children(func() {
						ui.Text(card.title).Style(s.Of(myarc.MutedStyle, s.FontSize(11)))
						value := card.value
						if i == 0 && p.Metric != nil {
							ui.Text(p.Metric)
						} else {
							ui.Text(value).Style(s.FontSize(18), s.FontWeight(s.Semibold))
						}
						ui.Box().Style(s.Of(s.Height(6), s.Radius(999), s.Background(s.Palette.SurfaceHover)))
						ui.Box().Style(s.Of(s.Width(90*card.bar), s.Height(6), s.Radius(999), s.Background(s.Palette.Accent)))
					})
				}
			})
		}
	})
	return hero
}

// Stat is a headline number with a small proof line. Spark holds relative
// bar heights for its tiny chart.
type Stat struct {
	Value   float64
	Prefix  string
	Suffix  string
	Label   string
	Context string
	Spark   []float32
}

// StatsBandProps configures StatsBand. Grid arranges the numbers in a
// hairline grid instead of an even row.
type StatsBandProps struct {
	Stats []Stat
	Grid  bool
}

// StatsBand adapts Arc's count-up band: each number is an animated value
// bound to its text, and the tiny visual is a native row of bars. The count
// starts shortly after the view appears rather than on a scroll event.
func StatsBand(p StatsBandProps) ui.Element {
	start := ui.NewSignal(ui.Current() == nil)
	if c := ui.Current(); c != nil {
		c.After(60*time.Millisecond, func() { start.Set(true) })
	}
	band := ui.Row().Style(s.Of(s.Gap(0), s.Align(s.Stretch), s.Padding(16, 0)))
	if p.Grid {
		band.Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(12))
	}
	band.Children(func() {
		for i, stat := range p.Stats {
			if i > 0 {
				ui.Box().Style(s.Of(s.Width(1), s.Background(s.Palette.Border)))
			}
			value := stat
			number := ui.AnimateTo(func() float32 {
				if start.Get() {
					return float32(value.Value)
				}
				return 0
			}, ui.Animation{Duration: myarc.DurationSlow, Ease: ui.EaseOut})
			ui.Column().Style(s.Of(s.Gap(6), s.Padding(16), s.Grow(1))).Children(func() {
				ui.Text(func() string {
					return value.Prefix + strconv.FormatFloat(float64(number.Get()), 'f', 0, 64) + value.Suffix
				}).Style(s.Of(s.FontSize(28), s.FontWeight(s.Bold)))
				ui.Text(value.Label).Style(s.Of(myarc.MutedStyle, s.FontSize(13)))
				ui.Row().Style(s.Of(s.Gap(3), s.Height(16), s.Align(s.End))).Children(func() {
					for _, h := range value.Spark {
						ui.Box().Style(s.Of(s.Width(4), s.Height(max(2, 16*h)), s.Radius(2), s.Background(s.Palette.Accent.Alpha(0.5))))
					}
				})
				if value.Context != "" {
					ui.Text(value.Context).Style(s.Of(myarc.MutedStyle, s.FontSize(11)))
				}
			})
		}
	})
	return band
}

// FAQ is one question and its answer; Topic groups it in the topic rail.
type FAQ struct {
	Topic    string
	Question string
	Answer   string
}

// FAQ modes choose the browsing surface of FaqSection.
const (
	FAQAccordion = iota
	FAQTopics
	FAQSearch
)

// FaqSectionProps configures FaqSection. Open holds the index of the visible
// answer, or -1 when they are all closed.
type FaqSectionProps struct {
	Questions []FAQ
	Mode      int
	Open      *ui.Signal[int]
	Query     *ui.Signal[string]
}

type faqRow struct {
	Index int
	FAQ
}

// FaqSection adapts Arc's accordion, topic rail and searchable list. The
// filtered list is a reactive binding and each answer is shown by the
// Open signal, so switching filters never rebuilds the whole page.
func FaqSection(p FaqSectionProps) ui.Element {
	if p.Open == nil {
		p.Open = ui.NewSignal(-1)
	}
	if p.Query == nil {
		p.Query = ui.NewSignal("")
	}
	section := ui.Column().Style(s.Of(s.Gap(16), s.Align(s.Stretch)))
	section.Children(func() {
		heading("Questions, answered", "The things people ask before they get started.")
		if p.Mode == FAQSearch {
			myarc.SearchField(p.Query, myarc.InputProps{Label: "Search questions", Placeholder: "Search the answers"})
		}
		if p.Mode == FAQTopics {
			topics := []string{"All"}
			seen := map[string]bool{"All": true}
			for _, q := range p.Questions {
				if !seen[q.Topic] {
					seen[q.Topic] = true
					topics = append(topics, q.Topic)
				}
			}
			ui.Row().Style(s.Of(s.Gap(6), s.Wrap(true))).Children(func() {
				for _, topic := range topics {
					name := topic
					myarc.Button(name, myarc.ButtonProps{
						Size:    myarc.SizeSM,
						Variant: myarc.VariantSecondary,
						OnClick: func() { p.Query.Set(name) },
					})
				}
			})
		}
		ui.For(func() []faqRow {
			query := strings.ToLower(p.Query.Get())
			rows := make([]faqRow, 0, len(p.Questions))
			for i, q := range p.Questions {
				if query == "" || strings.Contains(strings.ToLower(q.Question+q.Answer+q.Topic), query) {
					rows = append(rows, faqRow{Index: i, FAQ: q})
				}
			}
			return rows
		}, func(r faqRow) string { return r.Question }, func(r faqRow) {
			row := r
			ui.Column().Style(s.Of(s.Gap(6), s.Padding(12, 0), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))).Children(func() {
				myarc.Button(row.Question, myarc.ButtonProps{
					Variant: myarc.VariantGhost,
					OnClick: func() {
						if p.Open.Get() == row.Index {
							p.Open.Set(-1)
						} else {
							p.Open.Set(row.Index)
						}
					},
				}).Style(s.Justify(s.SpaceBetween))
				ui.Show(func() bool { return p.Open.Get() == row.Index }, func() {
					ui.Text(row.Answer).Style(s.Of(myarc.MutedStyle, s.FontSize(13), s.Padding(0, 0, 4, 14)))
				})
			})
		})
	})
	return section
}

// ContactSectionProps configures ContactSection. Topic is an index into the
// three default channels; Sent shows the confirmation in place of the form.
type ContactSectionProps struct {
	Email   *ui.Signal[string]
	Message *ui.Signal[string]
	Topic   *ui.Signal[int]
	Sent    *ui.Signal[bool]
	Office  string
	OnSend  func(topic, email, message string)
}

// ContactSection adapts Arc's validated contact form: the form becomes a
// confirmation in place, while the support and office cards stay usable as
// native links and text.
func ContactSection(p ContactSectionProps) ui.Element {
	if p.Email == nil {
		p.Email = ui.NewSignal("")
	}
	if p.Message == nil {
		p.Message = ui.NewSignal("")
	}
	if p.Topic == nil {
		p.Topic = ui.NewSignal(0)
	}
	if p.Sent == nil {
		p.Sent = ui.NewSignal(false)
	}
	topics := []string{"General", "Support", "Sales"}
	section := ui.Row().Style(s.Of(s.Gap(32), s.Align(s.Start), s.Padding(24, 0)))
	section.Children(func() {
		ui.Column().Style(s.Of(s.Gap(12), s.Grow(1))).Children(func() {
			heading("Talk to us", "Tell us what you need and we'll get back to you.")
			ui.Show(p.Sent,
				func() {
					ui.Text("Thanks — your message is on its way.").Style(s.Of(s.TextColor(s.Palette.Success), s.FontWeight(s.Semibold)))
					action("Send another", func() { p.Sent.Set(false) })
				},
				func() {
					myarc.SegmentedControl(p.Topic, topics...)
					myarc.Input(p.Email, myarc.InputProps{Label: "Email", Placeholder: "you@example.com"})
					myarc.Textarea(p.Message, myarc.InputProps{Label: "Message", Placeholder: "How can we help?"})
					myarc.SubmitButton("Send message", myarc.ButtonProps{
						Disabled: func() bool {
							return !validEmail(p.Email.Get()) || strings.TrimSpace(p.Message.Get()) == ""
						},
						OnClick: func() {
							if !validEmail(p.Email.Peek()) || strings.TrimSpace(p.Message.Peek()) == "" {
								return
							}
							p.Sent.Set(true)
							if p.OnSend != nil {
								p.OnSend(topics[p.Topic.Peek()], p.Email.Peek(), p.Message.Peek())
							}
						},
					})
				},
			)
		})
		ui.Column().Style(s.Of(s.Gap(12), s.Width(240))).Children(func() {
			ui.Text("Other ways").Style(s.FontWeight(s.Semibold))
			for _, item := range []struct{ title, detail string }{
				{"Email", "hello@example.com"},
				{"Chat", "Weekdays, 9–5"},
			} {
				entry := item
				panel(true).Children(func() {
					ui.Text(entry.title).Style(s.FontWeight(s.Semibold))
					ui.Text(entry.detail).Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
				})
			}
			panel(true).Children(func() {
				ui.Text("Office").Style(s.FontWeight(s.Semibold))
				ui.Text(p.Office).Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
			})
		})
	})
	return section
}
