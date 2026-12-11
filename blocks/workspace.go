package blocks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// Command is one searchable action in a CommandPalette.
type Command struct {
	Title    string
	Group    string
	Shortcut string
	Run      func()
}

// CommandPaletteProps configures CommandPalette. Open and Query are owned by
// the caller so the palette can be opened from anywhere in the window.
type CommandPaletteProps struct {
	Open     *ui.Signal[bool]
	Query    *ui.Signal[string]
	Commands []Command
	OnClose  func()
}

// CommandPalette adapts Arc's keyboard action surface: a native search field
// filters grouped actions, Cmd+K opens it and Escape closes it. Rows are real
// buttons, so Tab and Enter work without a custom focus implementation.
func CommandPalette(p CommandPaletteProps) ui.Element {
	if p.Open == nil {
		p.Open = ui.NewSignal(false)
	}
	if p.Query == nil {
		p.Query = ui.NewSignal("")
	}
	ui.Shortcut(ui.Cmd, ui.KeyK, func() { p.Open.Set(true) })
	ui.Shortcut(0, ui.KeyEscape, func() {
		if !p.Open.Peek() {
			return
		}
		p.Open.Set(false)
		if p.OnClose != nil {
			p.OnClose()
		}
	})

	shell := ui.Column().Style(s.Of(s.Gap(10), s.Padding(16), s.Radius(14),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
		s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: s.RGBA(0, 0, 0, 0.18)}),
		s.MaxHeight(400),
	))
	shell.Children(func() {
		ui.Show(p.Open, func() {
			myarc.SearchField(p.Query, myarc.InputProps{Label: "Search commands", Placeholder: "Type a command or search"})
			results := ui.ScrollView().Style(s.Of(s.Gap(4), s.MaxHeight(280)))
			results.Children(func() {
				ui.For(func() []Command {
					query := strings.ToLower(p.Query.Get())
					found := make([]Command, 0, len(p.Commands))
					for _, cmd := range p.Commands {
						if query == "" || strings.Contains(strings.ToLower(cmd.Title+" "+cmd.Group), query) {
							found = append(found, cmd)
						}
					}
					return found
				}, func(cmd Command) string { return cmd.Title }, func(cmd Command) {
					item := cmd
					myarc.Button(func() string { return item.Title }, myarc.ButtonProps{
						Variant: myarc.VariantGhost,
						OnClick: func() {
							if item.Run != nil {
								item.Run()
							}
							p.Open.Set(false)
							if p.OnClose != nil {
								p.OnClose()
							}
						},
					}).Children(func() {
						ui.Spacer()
						if item.Group != "" {
							ui.Text(item.Group).Style(s.Of(myarc.MutedStyle, s.FontSize(11)))
						}
						if item.Shortcut != "" {
							myarc.Kbd(item.Shortcut)
						}
					}).Style(s.Justify(s.Start))
				})
			})
			ui.Row().Style(s.Gap(10)).Children(func() {
				myarc.Kbd("↑↓")
				myarc.Kbd("↵")
				ui.Text("to select").Style(s.Of(myarc.MutedStyle, s.FontSize(11)))
			})
		})
	})
	return shell
}

// Notification is one item in a NotificationCenter.
type Notification struct {
	ID    string
	Title string
	Body  string
	Time  string
	Group string
	Read  bool
}

// NotificationCenterProps configures NotificationCenter. Items can be
// replaced by the app; OnRead runs when a row is opened.
type NotificationCenterProps struct {
	Items  *ui.Signal[[]Notification]
	Filter *ui.Signal[int]
	OnRead func(id string)
}

// NotificationCenter adapts Arc's grouped inbox: a reactive list keeps read
// state, the filter switches between all and unread, and disclosure reveals
// each note's detail without leaving the page.
func NotificationCenter(p NotificationCenterProps) ui.Element {
	if p.Items == nil {
		p.Items = ui.NewSignalFunc([]Notification{}, nil)
	}
	if p.Filter == nil {
		p.Filter = ui.NewSignal(0)
	}
	mark := func(id string, read bool) {
		next := make([]Notification, 0, len(p.Items.Peek()))
		for _, item := range p.Items.Peek() {
			if item.ID == id {
				item.Read = read
			}
			next = append(next, item)
		}
		p.Items.Set(next)
		if read && p.OnRead != nil {
			p.OnRead(id)
		}
	}
	center := ui.Column().Style(s.Of(s.Gap(12), s.Align(s.Stretch)))
	center.Children(func() {
		ui.Row().Style(s.Of(s.Gap(10), s.Align(s.Center))).Children(func() {
			heading("Notifications", "Updates from your workspace.")
			ui.Spacer()
			ui.Text(func() string {
				unread := 0
				for _, item := range p.Items.Get() {
					if !item.Read {
						unread++
					}
				}
				return fmt.Sprintf("%d unread", unread)
			}).Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
		})
		ui.Row().Style(s.Gap(10)).Children(func() {
			myarc.SegmentedControl(p.Filter, "All", "Unread")
			myarc.Button("Mark all read", myarc.ButtonProps{
				Size:    myarc.SizeSM,
				Variant: myarc.VariantOutline,
				Disabled: func() bool {
					for _, item := range p.Items.Get() {
						if !item.Read {
							return false
						}
					}
					return true
				},
				OnClick: func() {
					next := make([]Notification, 0, len(p.Items.Peek()))
					for _, item := range p.Items.Peek() {
						item.Read = true
						next = append(next, item)
					}
					p.Items.Set(next)
				},
			})
			myarc.Button("Clear", myarc.ButtonProps{
				Size:    myarc.SizeSM,
				Variant: myarc.VariantGhost,
				OnClick: func() { p.Items.Set(nil) },
			})
		})
		list := ui.ScrollView().Style(s.Of(s.Gap(6), s.MaxHeight(320)))
		list.Children(func() {
			ui.For(func() []Notification {
				rows := make([]Notification, 0, len(p.Items.Get()))
				for _, item := range p.Items.Get() {
					if p.Filter.Get() == 0 || !item.Read {
						rows = append(rows, item)
					}
				}
				return rows
			}, func(item Notification) string { return item.ID }, func(item Notification) {
				row := item
				ui.Column().Style(s.Of(s.Gap(6), s.Padding(12), s.Radius(10),
					s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))).Children(func() {
					ui.Row().Style(s.Gap(8)).Children(func() {
						ui.Box().Style(s.Of(
							s.Width(7), s.Height(7), s.Radius(999), s.Background(s.Palette.Accent),
							s.When(func() bool {
								for _, n := range p.Items.Get() {
									if n.ID == row.ID {
										return !n.Read
									}
								}
								return false
							}, s.Opacity(0)),
						))
						myarc.Button(row.Title, myarc.ButtonProps{
							Variant: myarc.VariantGhost,
							OnClick: func() { mark(row.ID, true) },
						}).Style(s.Justify(s.Start))
						ui.Spacer()
						ui.Text(row.Time).Style(s.Of(myarc.MutedStyle, s.FontSize(11)))
					})
					if row.Group != "" {
						chip(row.Group, myarc.VariantSecondary)
					}
					ui.Text(row.Body).Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
				})
			})
			ui.Show(func() bool {
				for _, item := range p.Items.Get() {
					if p.Filter.Get() == 0 || !item.Read {
						return false
					}
				}
				return true
			}, func() {
				myarc.EmptyState("All clear", "There are no notifications to show.", nil)
			})
		})
	})
	return center
}

// UploadFile is one selected file. Progress is a signal so an uploader can
// update it without replacing the list.
type UploadFile struct {
	Name     string
	Size     int64
	Progress *ui.Signal[float64]
	Error    string
}

// AddUploadPaths appends local paths to files, recording a readable error for
// files that cannot be read or exceed maxBytes (0 means no limit).
func AddUploadPaths(files *ui.Signal[[]UploadFile], paths []string, maxBytes int64) {
	next := append([]UploadFile(nil), files.Peek()...)
	for _, path := range paths {
		item := UploadFile{Name: filepath.Base(path), Progress: ui.NewSignal(float64(0))}
		info, err := os.Stat(path)
		switch {
		case err != nil:
			item.Error = "File could not be read"
		case maxBytes > 0 && info.Size() > maxBytes:
			item.Error = fmt.Sprintf("Larger than %d KB", maxBytes/1024)
			item.Size = info.Size()
		default:
			item.Size = info.Size()
			item.Progress.Set(1)
		}
		next = append(next, item)
	}
	files.Set(next)
}

// SetUploadProgress updates one file's progress in place.
func SetUploadProgress(files *ui.Signal[[]UploadFile], name string, value float64) {
	for _, item := range files.Peek() {
		if item.Name == name && item.Progress != nil {
			item.Progress.Set(value)
			return
		}
	}
}

// RemoveUpload drops one file from the list.
func RemoveUpload(files *ui.Signal[[]UploadFile], name string) {
	next := make([]UploadFile, 0, len(files.Peek()))
	for _, item := range files.Peek() {
		if item.Name != name {
			next = append(next, item)
		}
	}
	files.Set(next)
}

// FileUploadProps configures FileUpload. OnBrowse lets the host open its
// native file picker; dropped paths and picker results both go through
// AddUploadPaths.
type FileUploadProps struct {
	Files    *ui.Signal[[]UploadFile]
	MaxBytes int64
	Accept   string
	OnBrowse func()
	OnRemove func(name string)
}

// FileUpload adapts Arc's file-selection block: MyGo has no cross-platform
// picker widget, so the drop zone takes real files from the desktop and
// OnBrowse connects a host picker, while constraints and progress are
// enforced by the block itself.
func FileUpload(p FileUploadProps) ui.Element {
	if p.Files == nil {
		p.Files = ui.NewSignalFunc([]UploadFile{}, nil)
	}
	over := ui.NewSignal(false)
	wrap := ui.Column().Style(s.Of(s.Gap(12), s.Align(s.Stretch)))
	wrap.Children(func() {
		heading("Upload files", "Drop files here or choose them from your device.")
		zone := ui.Column().Style(s.Of(
			s.Gap(8), s.Padding(28), s.Align(s.Center), s.Radius(12),
			s.BorderWidth(2), s.BorderColor(s.Palette.Border),
			s.When(func() bool { return over.Get() },
				s.BorderColor(s.Palette.Accent), s.Background(s.Palette.Accent.Alpha(0.06)),
			),
		))
		zone.OnFileDragOver(func(in bool) { over.Set(in) })
		zone.OnFileDrop(func(paths []string) { AddUploadPaths(p.Files, paths, p.MaxBytes) })
		zone.Children(func() {
			ui.Text("Drop files to upload").Style(s.FontWeight(s.Semibold))
			myarc.Button("Choose files", myarc.ButtonProps{
				Variant: myarc.VariantOutline,
				OnClick: p.OnBrowse,
			})
			if p.Accept != "" {
				ui.Text("Accepted: " + p.Accept).Style(s.Of(myarc.MutedStyle, s.FontSize(11)))
			}
		})
		ui.For(p.Files, func(item UploadFile) string { return item.Name }, func(item UploadFile) {
			row := item
			ui.Row().Style(s.Of(s.Gap(12), s.Padding(10, 12), s.Radius(10),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))).Children(func() {
				ui.Column().Style(s.Of(s.Gap(4), s.Grow(1))).Children(func() {
					ui.Text(row.Name).Style(s.FontWeight(s.Semibold))
					ui.Text(fmt.Sprintf("%d KB", row.Size/1024)).Style(s.Of(myarc.MutedStyle, s.FontSize(11)))
					if row.Error != "" {
						ui.Text(row.Error).Style(s.Of(s.TextColor(s.Palette.Danger), s.FontSize(11)))
					} else if row.Progress != nil {
						myarc.Progress(row.Progress)
					}
				})
				myarc.IconButton("Remove "+row.Name, func() { ui.Text("×") }, myarc.ButtonProps{
					Variant: myarc.VariantGhost,
					OnClick: func() {
						RemoveUpload(p.Files, row.Name)
						if p.OnRemove != nil {
							p.OnRemove(row.Name)
						}
					},
				})
			})
		})
	})
	return wrap
}

// Plan is one pricing tier. YearlyPrice is shown when yearly billing is on.
type Plan struct {
	Name        string
	Price       string
	YearlyPrice string
	Description string
	Features    []string
	Featured    bool
}

// PlanComparisonProps configures PlanComparison.
type PlanComparisonProps struct {
	Plans    []Plan
	Period   *ui.Signal[int]
	Selected *ui.Signal[int]
	OnChoose func(index int)
}

// PlanComparison adapts Arc's pricing comparison: the billing switch is a
// segmented control and each price is a binding that follows it.
func PlanComparison(p PlanComparisonProps) ui.Element {
	if p.Period == nil {
		p.Period = ui.NewSignal(0)
	}
	if p.Selected == nil {
		p.Selected = ui.NewSignal(-1)
	}
	plans := p.Plans
	wrap := ui.Column().Style(s.Of(s.Gap(18), s.Align(s.Stretch)))
	wrap.Children(func() {
		heading("Choose your plan", "Switch billing any time; changes are prorated.")
		ui.Row().Children(func() {
			myarc.SegmentedControl(p.Period, "Monthly", "Yearly")
			ui.Spacer()
			ui.Text(func() string {
				if p.Period.Get() == 1 {
					return "Two months free"
				}
				return "Billed monthly"
			}).Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
		})
		ui.Row().Style(s.Of(s.Gap(14), s.Align(s.Start), s.Wrap(true))).Children(func() {
			for i, plan := range plans {
				idx := i
				item := plan
				card := panel(false).Style(s.Of(s.Gap(10), s.Width(240),
					s.When(func() bool { return item.Featured },
						s.BorderColor(s.Palette.Accent), s.BorderWidth(2),
					),
					s.When(func() bool { return p.Selected.Get() == idx },
						s.Background(s.Palette.Accent.Alpha(0.06)),
					),
				))
				card.Children(func() {
					ui.Row().Style(s.Gap(8)).Children(func() {
						ui.Text(item.Name).Style(s.FontSize(16), s.FontWeight(s.Semibold))
						if item.Featured {
							chip("Popular", myarc.VariantDefault)
						}
					})
					ui.Text(item.Description).Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
					ui.Text(func() string {
						if p.Period.Get() == 1 && item.YearlyPrice != "" {
							return item.YearlyPrice
						}
						return item.Price
					}).Style(s.FontSize(28), s.FontWeight(s.Bold))
					myarc.Separator()
					for _, feature := range item.Features {
						ui.Row().Style(s.Gap(6)).Children(func() {
							ui.Text("✓").Style(s.TextColor(s.Palette.Success))
							ui.Text(feature).Style(s.FontSize(13))
						})
					}
					myarc.Button(func() string {
						if p.Selected.Get() == idx {
							return "Selected"
						}
						return "Choose " + item.Name
					}, myarc.ButtonProps{
						Variant: myarc.VariantSecondary,
						OnClick: func() {
							p.Selected.Set(idx)
							if p.OnChoose != nil {
								p.OnChoose(idx)
							}
						},
					})
				})
			}
		})
	})
	return wrap
}

// ComparisonRow is one feature comparison.
type ComparisonRow struct {
	Feature   string
	Ours      string
	Theirs    string
	Highlight bool
}

// ComparisonTableProps configures ComparisonTable. Narrow switches to the
// stacked phone layout.
type ComparisonTableProps struct {
	Rows        []ComparisonRow
	OursLabel   string
	TheirsLabel string
	Narrow      *ui.Signal[bool]
}

// ComparisonTable adapts Arc's us-versus-them table: a highlighted native
// column on wide layouts and the same data as stacked cards when Narrow is
// set. The header row stays at the top of the block.
func ComparisonTable(p ComparisonTableProps) ui.Element {
	if p.Narrow == nil {
		p.Narrow = ui.NewSignal(false)
	}
	if p.OursLabel == "" {
		p.OursLabel = "Us"
	}
	if p.TheirsLabel == "" {
		p.TheirsLabel = "Others"
	}
	rows := p.Rows
	table := ui.Column().Style(s.Of(s.Gap(0), s.Align(s.Stretch)))
	table.Children(func() {
		heading("How we compare", "The details that matter, side by side.")
		ui.Show(p.Narrow,
			func() {
				ui.For(rows, func(row ComparisonRow) string { return row.Feature }, func(row ComparisonRow) {
					item := row
					ui.Column().Style(s.Of(s.Gap(6), s.Padding(12), s.Radius(10), s.Background(s.Palette.Surface),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border))).Children(func() {
						ui.Text(item.Feature).Style(s.FontWeight(s.Semibold))
						ui.Row().Style(s.Of(s.Gap(8), s.Justify(s.SpaceBetween))).Children(func() {
							ui.Text(p.OursLabel + ": " + item.Ours).Style(s.TextColor(s.Palette.Accent))
							ui.Text(p.TheirsLabel + ": " + item.Theirs).Style(myarc.MutedStyle)
						})
					})
				})
			},
			func() {
				ui.Row().Style(s.Of(s.Padding(10, 12), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))).Children(func() {
					ui.Text("Feature").Style(s.Of(s.Grow(1), s.FontWeight(s.Semibold)))
					ui.Text(p.OursLabel).Style(s.Of(s.Width(140), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent)))
					ui.Text(p.TheirsLabel).Style(s.Of(s.Width(140), s.FontWeight(s.Semibold), myarc.MutedStyle))
				})
				ui.For(rows, func(row ComparisonRow) string { return row.Feature }, func(row ComparisonRow) {
					item := row
					ui.Row().Style(s.Of(s.Padding(10, 12), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))).Children(func() {
						ui.Text(item.Feature).Style(s.Grow(1))
						ui.Box().Style(s.Of(s.Width(140), s.Padding(0, 8), s.Radius(6),
							s.When(func() bool { return item.Highlight }, s.Background(s.Palette.Accent.Alpha(0.08))),
						)).Children(func() {
							ui.Text(item.Ours).Style(s.TextColor(s.Palette.Accent))
						})
						ui.Text(item.Theirs).Style(s.Of(s.Width(140), myarc.MutedStyle))
					})
				})
			},
		)
	})
	return table
}

// CtaMode selects the shape of a CtaSection.
type CtaMode uint8

const (
	CTACentered CtaMode = iota
	CTASplit
	CTABanner
)

// CtaSectionProps configures CtaSection. Dismissed only affects the banner;
// SetupDone tracks the split layout's setup card.
type CtaSectionProps struct {
	Mode         CtaMode
	Title        string
	Description  string
	PrimaryLabel string
	OnPrimary    func()
	Dismissed    *ui.Signal[bool]
	SetupDone    *ui.Signal[bool]
}

// CtaSection adapts Arc's three closing calls to action. The banner can be
// dismissed, and the split layout carries a small setup card whose checkboxes
// are real native controls.
func CtaSection(p CtaSectionProps) ui.Element {
	if p.Dismissed == nil {
		p.Dismissed = ui.NewSignal(false)
	}
	if p.SetupDone == nil {
		p.SetupDone = ui.NewSignal(false)
	}
	if p.Title == "" {
		p.Title = "Make the switch today"
	}
	if p.PrimaryLabel == "" {
		p.PrimaryLabel = "Get started"
	}
	step1 := ui.NewSignal(false)
	step2 := ui.NewSignal(false)
	ui.Watch(func() bool { return step1.Get() && step2.Get() }, func(done, _ bool) {
		p.SetupDone.Set(done)
	})

	section := ui.Column().Style(s.Of(s.Gap(16), s.Padding(32, 0), s.Align(s.Stretch)))
	section.Children(func() {
		ui.Show(func() bool { return !p.Dismissed.Get() }, func() {
			switch p.Mode {
			case CTABanner:
				ui.Row().Style(s.Of(s.Gap(16), s.Padding(14, 18), s.Radius(12),
					s.Background(s.Palette.Accent.Alpha(0.08)), s.Align(s.Center))).Children(func() {
					ui.Column().Style(s.Gap(4)).Children(func() {
						ui.Text(p.Title).Style(s.FontWeight(s.Semibold))
						ui.Text(p.Description).Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
					})
					ui.Spacer()
					myarc.Button(p.PrimaryLabel, myarc.ButtonProps{Size: myarc.SizeSM, OnClick: p.OnPrimary})
					myarc.IconButton("Dismiss", func() { ui.Text("×") }, myarc.ButtonProps{
						Variant: myarc.VariantGhost,
						OnClick: func() { p.Dismissed.Set(true) },
					})
				})
			case CTASplit:
				ui.Row().Style(s.Of(s.Gap(32), s.Align(s.Center))).Children(func() {
					ui.Column().Style(s.Of(s.Gap(12), s.Grow(1))).Children(func() {
						heading(p.Title, p.Description)
						myarc.Button(p.PrimaryLabel, myarc.ButtonProps{OnClick: p.OnPrimary})
					})
					panel(false).Style(s.Width(260)).Children(func() {
						ui.Text("Get set up").Style(s.FontWeight(s.Semibold))
						myarc.Checkbox(step1, "Create a workspace", myarc.ChoiceProps{})
						myarc.Checkbox(step2, "Invite a teammate", myarc.ChoiceProps{})
						ui.Text(func() string {
							if p.SetupDone.Get() {
								return "Setup complete"
							}
							return "Two steps left"
						}).Style(s.Of(myarc.MutedStyle, s.FontSize(12)))
					})
				})
			default:
				ui.Column().Style(s.Of(s.Gap(12), s.Align(s.Center), s.Padding(40), s.Radius(16),
					s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))).Children(func() {
					heading(p.Title, p.Description)
					myarc.Button(p.PrimaryLabel, myarc.ButtonProps{Size: myarc.SizeLG, OnClick: p.OnPrimary})
				})
			}
		})
	})
	return section
}
