package blocks

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// Release is one entry in a changelog feed.
type Release struct {
	Version string
	Date    string
	Month   string
	Tag     string
	Title   string
	Body    string
}

// ChangelogFeedProps configures ChangelogFeed. Filter selects a tag and Open
// selects the release whose notes are expanded.
type ChangelogFeedProps struct {
	Releases []Release
	Filter   *ui.Signal[int]
	Open     *ui.Signal[int]
}

type releaseRow struct {
	Index int
	Release
}

// ChangelogFeed adapts Arc's month-by-month release notes: a MyGo scroll view
// holds the feed, tabs filter it reactively and the selected entry opens in
// place instead of navigating away.
func ChangelogFeed(p ChangelogFeedProps) ui.Element {
	if p.Filter == nil {
		p.Filter = ui.NewSignal(0)
	}
	if p.Open == nil {
		p.Open = ui.NewSignal(-1)
	}
	tags := []string{"All"}
	seen := map[string]bool{"All": true}
	for _, r := range p.Releases {
		if r.Tag != "" && !seen[r.Tag] {
			seen[r.Tag] = true
			tags = append(tags, r.Tag)
		}
	}
	feed := ui.Column().Style(s.Of(s.Gap(14), s.Align(s.Stretch)))
	feed.Children(func() {
		heading("What's new", "Every change, in the order it shipped.")
		myarc.Tabs(p.Filter, tags...)
		feed := ui.ScrollView().Style(s.Of(s.MaxHeight(340), s.Gap(6), s.Padding(4, 0)))
		feed.Children(func() {
			ui.For(func() []releaseRow {
				tag := tags[p.Filter.Get()]
				rows := make([]releaseRow, 0, len(p.Releases))
				for i, r := range p.Releases {
					if tag == "All" || r.Tag == tag {
						rows = append(rows, releaseRow{Index: i, Release: r})
					}
				}
				return rows
			}, func(r releaseRow) string { return r.Version }, func(r releaseRow) {
				row := r
				ui.Column().Style(s.Of(
					s.Gap(6), s.Padding(12), s.Radius(10),
					s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				)).Children(func() {
					ui.Row().Style(s.Of(s.Gap(10), s.Align(s.Center))).Children(func() {
						ui.Text(row.Version).Style(s.FontWeight(s.Semibold))
						if row.Tag != "" {
							chip(row.Tag, myarc.VariantSecondary)
						}
						ui.Spacer()
						ui.Text(row.Date).Style(s.Of(myarc.MutedStyle, s.FontSize(11)))
					})
					myarc.Button(row.Title, myarc.ButtonProps{
						Variant: myarc.VariantGhost,
						OnClick: func() {
							if p.Open.Get() == row.Index {
								p.Open.Set(-1)
							} else {
								p.Open.Set(row.Index)
							}
						},
					}).Style(s.Justify(s.Start))
					ui.Show(func() bool { return p.Open.Get() == row.Index }, func() {
						ui.Text(row.Body).Style(s.Of(myarc.MutedStyle, s.FontSize(13)))
					})
				})
			})
		})
	})
	return feed
}

// Post is a blog article in the grid. Body is shown in the in-place reader.
type Post struct {
	ID       string
	Title    string
	Excerpt  string
	Category string
	Date     string
	ReadTime string
	Body     string
}

// BlogGridProps configures BlogGrid. Filter is an index into the derived
// category list, Page the visible page and Open the ID of the reader article.
type BlogGridProps struct {
	Posts    []Post
	Filter   *ui.Signal[int]
	Page     *ui.Signal[int]
	Open     *ui.Signal[string]
	PageSize int
}

func blogCategories(posts []Post) []string {
	categories := []string{"All"}
	seen := map[string]bool{"All": true}
	for _, post := range posts {
		if !seen[post.Category] {
			seen[post.Category] = true
			categories = append(categories, post.Category)
		}
	}
	return categories
}

func blogPageCount(posts []Post, category string, pageSize int) int {
	count := 0
	for _, post := range posts {
		if category == "All" || post.Category == category {
			count++
		}
	}
	if pageSize <= 0 {
		pageSize = 3
	}
	return max(1, (count+pageSize-1)/pageSize)
}

// BlogGrid adapts Arc's blog index with native cards: categories and paging
// are reactive bindings, and the reader replaces the grid until dismissed.
func BlogGrid(p BlogGridProps) ui.Element {
	if p.Filter == nil {
		p.Filter = ui.NewSignal(0)
	}
	if p.Page == nil {
		p.Page = ui.NewSignal(0)
	}
	if p.Open == nil {
		p.Open = ui.NewSignal("")
	}
	if p.PageSize <= 0 {
		p.PageSize = 3
	}
	categories := blogCategories(p.Posts)
	posts := p.Posts

	articleCard := func(post Post) {
		item := post
		ui.Column().Style(s.Of(
			myarc.CardStyle, s.Gap(8), s.Grow(1), s.Width(200),
			s.Hover(s.BorderColor(s.Palette.Accent)),
		)).Children(func() {
			chip(item.Category, myarc.VariantSecondary)
			myarc.Button(item.Title, myarc.ButtonProps{
				Variant: myarc.VariantLink,
				OnClick: func() { p.Open.Set(item.ID) },
			}).Style(s.Align(s.Start))
			ui.Text(item.Excerpt).Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
			ui.Text(item.Date + " · " + item.ReadTime).Style(s.Of(myarc.MutedStyle, s.FontSize(11)))
		})
	}

	grid := ui.Column().Style(s.Of(s.Gap(16), s.Align(s.Stretch)))
	grid.Children(func() {
		ui.Show(func() bool { return p.Open.Get() != "" },
			func() {
				ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(10))).Children(func() {
					ui.Text(func() string {
						id := p.Open.Get()
						for _, post := range posts {
							if post.ID == id {
								return post.Title
							}
						}
						return "Article"
					}).Style(s.FontSize(22), s.FontWeight(s.Semibold))
					ui.Text(func() string {
						id := p.Open.Get()
						for _, post := range posts {
							if post.ID == id {
								return post.Body
							}
						}
						return ""
					}).Style(myarc.MutedStyle)
					action("Back to all posts", func() { p.Open.Set("") })
				})
			},
			func() {
				heading("From the blog", "Notes on building calmer software.")
				if len(posts) > 0 {
					featured := posts[0]
					ui.Column().Style(s.Of(myarc.CardStyle, s.Gap(8))).Children(func() {
						eyebrow("Featured")
						myarc.Button(featured.Title, myarc.ButtonProps{
							Size:    myarc.SizeLG,
							Variant: myarc.VariantLink,
							OnClick: func() { p.Open.Set(featured.ID) },
						}).Style(s.Align(s.Start))
						ui.Text(featured.Excerpt).Style(myarc.MutedStyle)
					})
				}
				ui.Row().Style(s.Of(s.Gap(6), s.Wrap(true))).Children(func() {
					for i, category := range categories {
						idx := i
						myarc.Button(category, myarc.ButtonProps{
							Size:    myarc.SizeSM,
							Variant: myarc.VariantSecondary,
							OnClick: func() {
								p.Filter.Set(idx)
								p.Page.Set(0)
							},
						})
					}
				})
				ui.Row().Style(s.Of(s.Gap(12), s.Wrap(true))).Children(func() {
					ui.For(func() []Post {
						category := categories[p.Filter.Get()]
						start := p.Page.Get() * p.PageSize
						visible := make([]Post, 0, p.PageSize)
						index := 0
						for _, post := range posts[1:] {
							if category != "All" && post.Category != category {
								continue
							}
							if index >= start && len(visible) < p.PageSize {
								visible = append(visible, post)
							}
							index++
						}
						return visible
					}, func(post Post) string { return post.ID }, articleCard)
				})
				ui.Row().Style(s.Of(s.Gap(10), s.Align(s.Center))).Children(func() {
					myarc.Button("Previous", myarc.ButtonProps{
						Size:     myarc.SizeSM,
						Variant:  myarc.VariantOutline,
						Disabled: func() bool { return p.Page.Get() == 0 },
						OnClick:  func() { p.Page.Set(max(0, p.Page.Get()-1)) },
					})
					ui.Text(func() string {
						return fmt.Sprintf("Page %d of %d", p.Page.Get()+1,
							blogPageCount(posts[min(1, len(posts)):], categories[p.Filter.Get()], p.PageSize))
					}).Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
					myarc.Button("Next", myarc.ButtonProps{
						Size:    myarc.SizeSM,
						Variant: myarc.VariantOutline,
						Disabled: func() bool {
							return p.Page.Get()+1 >= blogPageCount(posts[min(1, len(posts)):], categories[p.Filter.Get()], p.PageSize)
						},
						OnClick: func() {
							pages := blogPageCount(posts[min(1, len(posts)):], categories[p.Filter.Get()], p.PageSize)
							p.Page.Set(min(pages-1, p.Page.Get()+1))
						},
					})
				})
			},
		)
	})
	return grid
}

// Issue is one past newsletter issue shown in the stack.
type Issue struct {
	Number string
	Title  string
	Date   string
}

// NewsletterSignupProps configures NewsletterSignup.
type NewsletterSignupProps struct {
	Email       *ui.Signal[string]
	Subscribed  *ui.Signal[bool]
	Issues      []Issue
	OnSubscribe func(email string)
}

// NewsletterSignup adapts Arc's stacked-issues signup: the stack is made of
// native cards and subscribing brings a new, addressed issue to the front.
func NewsletterSignup(p NewsletterSignupProps) ui.Element {
	if p.Email == nil {
		p.Email = ui.NewSignal("")
	}
	if p.Subscribed == nil {
		p.Subscribed = ui.NewSignal(false)
	}
	issues := p.Issues
	if len(issues) == 0 {
		issues = []Issue{
			{"#24", "Designing for quiet", "Dec 2026"},
			{"#23", "Small interfaces", "Nov 2026"},
			{"#22", "The state of focus", "Oct 2026"},
		}
	}
	wrap := ui.Row().Style(s.Of(s.Gap(40), s.Align(s.Center), s.Padding(32, 0)))
	wrap.Children(func() {
		ui.Column().Style(s.Of(s.Gap(12), s.Grow(1))).Children(func() {
			heading("The Monday letter", "One useful idea about interfaces, every week.")
			ui.Show(p.Subscribed,
				func() {
					ui.Text("You're in. Your next issue is ready.").Style(s.Of(s.TextColor(s.Palette.Success), s.FontWeight(s.Semibold)))
				},
				func() {
					myarc.Input(p.Email, myarc.InputProps{Label: "Email", Placeholder: "you@example.com"})
					myarc.Button("Subscribe", myarc.ButtonProps{
						Disabled: func() bool { return !validEmail(p.Email.Get()) },
						OnClick: func() {
							p.Subscribed.Set(true)
							if p.OnSubscribe != nil {
								p.OnSubscribe(p.Email.Peek())
							}
						},
					})
				},
			)
		})
		stack := ui.ZStack().Style(s.Of(s.Width(280), s.Height(230)))
		stack.Children(func() {
			for i, issue := range issues {
				item := issue
				ui.Column().Style(s.Of(
					s.Width(260), s.Height(190), s.Padding(16), s.Gap(8),
					s.Radius(12), s.Background(s.Palette.Surface),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Y(float32(i)*10), s.Scale(1-float32(i)*0.04),
				)).Children(func() {
					eyebrow("Issue " + item.Number)
					ui.Text(item.Title).Style(s.FontSize(16), s.FontWeight(s.Semibold))
					ui.Text(item.Date).Style(s.Of(myarc.MutedStyle, s.FontSize(11)))
				})
			}
			ui.Show(p.Subscribed, func() {
				ui.Column().Style(s.Of(
					s.Width(260), s.Padding(18), s.Gap(8), s.Radius(12),
					s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
					s.Shadow(s.BoxShadow{Y: 10, Blur: 24, Color: s.RGBA(0, 0, 0, 0.2)}),
				)).Children(func() {
					eyebrow("Next issue")
					ui.Text(func() string { return "Addressed to " + p.Email.Get() }).Style(s.FontWeight(s.Semibold))
					ui.Text("Arrives Monday morning").Style(s.FontSize(12))
				})
			})
		})
	})
	return wrap
}

// EmptyScene is one tab of the empty-state sampler.
type EmptyScene struct {
	Tab         string
	Title       string
	Description string
	Action      string
	OnAction    func()
}

// EmptyStatesProps configures EmptyStates. Selected chooses the scene.
type EmptyStatesProps struct {
	Scenes   []EmptyScene
	Selected *ui.Signal[int]
}

// EmptyStates adapts Arc's four morphing empty states: one native
// illustration area is rebuilt for the selected scene while the title,
// explanation and action come from the same scene value.
func EmptyStates(p EmptyStatesProps) ui.Element {
	if p.Selected == nil {
		p.Selected = ui.NewSignal(0)
	}
	scenes := p.Scenes
	if len(scenes) == 0 {
		scenes = []EmptyScene{
			{"Inbox", "Nothing here yet", "New messages will land in this space.", "Compose a message", nil},
			{"Projects", "No projects yet", "Create one to start tracking your work.", "New project", nil},
			{"Search", "No matches found", "Try a different word or clear the filters.", "Clear search", nil},
			{"Activity", "All caught up", "There's nothing new since your last visit.", "Refresh", nil},
		}
	}
	labels := make([]string, len(scenes))
	for i, scene := range scenes {
		labels[i] = scene.Tab
	}
	wrap := ui.Column().Style(s.Of(s.Gap(16), s.Align(s.Center)))
	wrap.Children(func() {
		myarc.SegmentedControl(p.Selected, labels...)
		ui.DynamicOn(p.Selected.Get, func(index int) {
			if index < 0 || index >= len(scenes) {
				return
			}
			scene := scenes[index]
			ui.ZStack().Style(s.Of(s.Width(160), s.Height(100))).Children(func() {
				ui.Box().Style(s.Of(s.Width(90), s.Height(60), s.Radius(999),
					s.Background(s.Palette.SurfaceHover)))
				switch index % 4 {
				case 0:
					ui.Box().Style(s.Of(s.Width(70), s.Height(44), s.Radius(8),
						s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
				case 1:
					ui.Box().Style(s.Of(s.Width(48), s.Height(48), s.Radius(10),
						s.Background(s.Palette.Accent.Alpha(0.18))))
				case 2:
					ui.Box().Style(s.Of(s.Width(12), s.Height(12), s.Radius(999),
						s.Background(s.Palette.Accent)))
				default:
					ui.Box().Style(s.Of(s.Width(60), s.Height(6), s.Radius(999),
						s.Background(s.Palette.Success.Alpha(0.5))))
				}
			})
			myarc.EmptyState(scene.Title, scene.Description, func() {
				if scene.Action != "" {
					myarc.Button(scene.Action, myarc.ButtonProps{OnClick: scene.OnAction})
				}
			})
		})
	})
	return wrap
}
