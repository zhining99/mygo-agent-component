package fields

import (
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

// PasswordFieldProps configures PasswordField.
type PasswordFieldProps struct {
	FieldProps
	OnSubmit func()
}

// PasswordField hides sensitive text behind a reveal control. Password is
// a property of MyGo's TextInput, so the field keeps input-method and
// assistive-technology behavior while the button only changes visibility.
func PasswordField(value *ui.Signal[string], p PasswordFieldProps) ui.Element {
	revealed := ui.NewSignal(false)
	return fieldShell(p.FieldProps, func() {
		row := ui.Row().Style(s.Of(fieldStyle(p.FieldProps), s.Gap(6), s.Align(s.Center)))
		row.Children(func() {
			in := ui.TextInput(value)
			in.Password(func() bool { return !revealed.Get() }).Placeholder(p.Placeholder)
			if p.OnSubmit != nil {
				in.OnSubmit(p.OnSubmit)
			}
			in.Label(p.Label).Style(s.Of(s.Grow(1), s.MinWidth(120), s.BorderWidth(0), s.Background(s.Transparent)))
			if p.Disabled != nil {
				in.Disabled(p.Disabled)
			}
			ui.Button(func() string {
				if revealed.Get() {
					return "Hide"
				}
				return "Show"
			}).Label("Toggle password visibility").OnClick(func() {
				revealed.Set(!revealed.Peek())
			}).Style(s.Of(s.Padding(5, 8), s.Radius(myarc.CornerRadius(myarc.SizeSM)),
				s.TextColor(s.Palette.Accent), myarc.FocusRing))
		})
	})
}

// PasswordStrengthProps configures PasswordStrength.
type PasswordStrengthProps struct {
	FieldProps
	MinLength int
}

// PasswordStrength is a four-segment meter that follows a password as it
// is typed. The score is computed in a binding, not when the view is made.
func PasswordStrength(password *ui.Signal[string], p PasswordStrengthProps) ui.Element {
	score := func() int { return PasswordScore(password.Get(), p.MinLength) }
	name := func() string {
		switch score() {
		case 0:
			return "Empty"
		case 1:
			return "Weak"
		case 2:
			return "Fair"
		case 3:
			return "Good"
		default:
			return "Strong"
		}
	}
	col := ui.Column().Style(s.Of(s.Gap(5)))
	col.Children(func() {
		if p.Label != "" {
			ui.Text(p.Label).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		}
		ui.Text(func() string { return "Strength: " + name() }).Style(s.FontSize(12))
		ui.Row().Style(s.Of(s.Gap(3))).Children(func() {
			for i := range 4 {
				index := i
				ui.Box().Style(s.Of(s.Height(4), s.Grow(1), s.Radius(999),
					s.Background(s.Palette.SurfaceHover),
					s.When(func() bool { return score() > index }, s.Background(strengthColor(index)))))
			}
		})
	})
	return col
}

// PasswordScore rates a password from 0 to 4 using length and character
// variety. min is the shortest acceptable length, 8 when not specified.
func PasswordScore(password string, min int) int {
	if min <= 0 {
		min = 8
	}
	if password == "" {
		return 0
	}
	n := len([]rune(password))
	score := 0
	if n >= min {
		score++
	}
	if n >= min+4 {
		score++
	}
	var lower, upper, digit, symbol bool
	for _, r := range password {
		switch {
		case r >= 'a' && r <= 'z':
			lower = true
		case r >= 'A' && r <= 'Z':
			upper = true
		case r >= '0' && r <= '9':
			digit = true
		default:
			symbol = true
		}
	}
	classes := 0
	for _, has := range []bool{lower, upper, digit, symbol} {
		if has {
			classes++
		}
	}
	if classes >= 3 {
		score++
	}
	if classes == 4 && n >= min+4 {
		score++
	}
	if score > 4 {
		score = 4
	}
	return score
}

func strengthColor(index int) s.Color {
	switch index {
	case 0:
		return s.Palette.Danger
	case 1:
		return s.Palette.Danger
	case 2:
		return s.Palette.Accent
	default:
		return s.Palette.Success
	}
}

// TagInputProps configures TagInput.
type TagInputProps struct {
	FieldProps
	Max      int
	OnChange func([]string)
}

// TagInput turns short entries into removable chips. The bound signal holds
// the tags; the draft is local and is cleared after each addition. Enter
// and the Add button commit, so it works without a keyboard shortcut.
func TagInput(value *ui.Signal[[]string], p TagInputProps) ui.Element {
	draft := ui.NewSignal("")
	add := func() {
		tag := strings.TrimSpace(draft.Peek())
		current := value.Peek()
		if tag == "" || (p.Max > 0 && len(current) >= p.Max) || slices.Contains(current, tag) {
			draft.Set("")
			return
		}
		next := append(append([]string(nil), current...), tag)
		value.Set(next)
		draft.Set("")
		if p.OnChange != nil {
			p.OnChange(next)
		}
	}
	remove := func(tag string) {
		current := value.Peek()
		next := make([]string, 0, len(current))
		for _, t := range current {
			if t != tag {
				next = append(next, t)
			}
		}
		value.Set(next)
		if p.OnChange != nil {
			p.OnChange(next)
		}
	}
	full := func() bool { return p.Max > 0 && len(value.Get()) >= p.Max }
	invalid := invalidBinding(p.FieldProps, full)

	return fieldShell(FieldProps{
		Label: p.Label, Placeholder: p.Placeholder, Size: p.Size,
		Invalid: invalid, Message: p.Message, Disabled: p.Disabled,
	}, func() {
		col := ui.Column().Style(s.Of(s.Gap(6)))
		col.Children(func() {
			ui.For(func() []string { return value.Get() }, func(tag string) string { return tag }, func(tag string) {
				chip := ui.Row().Style(s.Of(s.Gap(4), s.Padding(3, 8), s.Radius(999),
					s.Background(s.Palette.SurfaceHover), s.Align(s.Center)))
				chip.Children(func() {
					ui.Text(tag).Style(s.FontSize(12))
					ui.Button("×").Label("Remove " + tag).OnClick(func() { remove(tag) }).
						Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Cursor(s.CursorPointer)))
				})
			})
			row := ui.Row().Style(s.Of(fieldStyle(FieldProps{Size: p.Size, Invalid: invalid}),
				s.Gap(6), s.Align(s.Center)))
			row.Children(func() {
				in := ui.TextInput(draft)
				in.Placeholder(p.Placeholder).OnSubmit(add)
				in.Label(p.Label).Style(s.Of(s.Grow(1), s.MinWidth(100), s.BorderWidth(0), s.Background(s.Transparent)))
				if p.Disabled != nil {
					in.Disabled(p.Disabled)
				}
				ui.Button("Add").Label("Add tag").OnClick(add).Style(s.Of(
					s.Padding(4, 8), s.Radius(myarc.CornerRadius(myarc.SizeSM)),
					s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
					myarc.FocusRing, myarc.DisabledStyle,
				)).Disabled(func() bool { return full() || (p.Disabled != nil && p.Disabled()) })
			})
		})
	})
}

// MentionInputProps configures MentionInput.
type MentionInputProps struct {
	FieldProps
	People   []string
	Channels []string
	OnChange func(string)
}

// MentionInput is a text area with @person and #channel suggestions at the
// end of the word being typed. It is an adaptation of Arc's token mentions:
// MyGo has no token editor, so mentions are plain text tokens and choosing
// a suggestion replaces the trailing token in the bound string.
func MentionInput(value *ui.Signal[string], p MentionInputProps) ui.Element {
	query := ui.NewSignal("")
	kind := ui.NewSignal(byte(0))
	known := false
	ui.Watch(value.Get, func(v, _ string) {
		token := trailingToken(v)
		if len(token) > 1 && (token[0] == '@' || token[0] == '#') {
			kind.Set(token[0])
			query.Set(strings.ToLower(token[1:]))
		} else {
			kind.Set(0)
			query.Set("")
		}
		if known && p.OnChange != nil {
			p.OnChange(v)
		}
		known = true
	})
	matches := func() []string {
		q := query.Get()
		var list []string
		names := p.People
		prefix := "@"
		if kind.Get() == '#' {
			names = p.Channels
			prefix = "#"
		}
		if kind.Get() == 0 {
			return nil
		}
		for _, name := range names {
			if strings.HasPrefix(strings.ToLower(name), q) {
				list = append(list, prefix+name)
			}
		}
		return list
	}
	complete := func(choice string) {
		current := value.Peek()
		token := trailingToken(current)
		if token == "" {
			return
		}
		next := current[:len(current)-len(token)] + choice + " "
		value.Set(next)
		query.Set("")
	}

	return fieldShell(p.FieldProps, func() {
		col := ui.Column().Style(s.Of(s.Gap(4)))
		col.Children(func() {
			area := ui.TextArea(value).Placeholder(p.Placeholder).Label(p.Label).
				Style(s.Of(fieldStyle(p.FieldProps), s.MinHeight(96)))
			if p.Disabled != nil {
				area.Disabled(p.Disabled)
			}
			ui.Show(func() bool { return len(matches()) > 0 }, func() {
				list := ui.Column().Style(s.Of(s.Padding(4), s.Gap(2), s.Radius(myarc.CornerRadius(myarc.SizeSM)),
					s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
				list.Children(func() {
					ui.For(func() []string { return matches() }, func(choice string) string { return choice }, func(choice string) {
						ui.Button(choice).Label("Insert " + choice).OnClick(func() { complete(choice) }).
							Style(s.Of(s.Padding(4, 8), s.Radius(5), s.Background(s.Transparent),
								s.Hover(s.Background(s.Palette.SurfaceHover))))
					})
				})
			})
		})
	})
}

func trailingToken(text string) string {
	at := strings.LastIndexAny(text, " \t\r\n")
	if at < 0 {
		return text
	}
	return text[at+1:]
}

// InlineEditProps configures InlineEdit.
type InlineEditProps struct {
	FieldProps
	OnCommit func(string)
}

// InlineEdit renames in place: the label is a button until it is pressed,
// then the same spot becomes a field. Enter commits, Escape cancels and
// moving focus away commits.
func InlineEdit(value *ui.Signal[string], p InlineEditProps) ui.Element {
	editing := ui.NewSignal(false)
	draft := ui.NewSignal("")
	cancelled := false
	begin := func() {
		draft.Set(value.Peek())
		cancelled = false
		editing.Set(true)
	}
	commit := func() {
		if !editing.Peek() {
			return
		}
		if !cancelled {
			text := draft.Peek()
			value.Set(text)
			if p.OnCommit != nil {
				p.OnCommit(text)
			}
		}
		editing.Set(false)
	}
	cancel := func() {
		cancelled = true
		editing.Set(false)
	}
	return fieldShell(p.FieldProps, func() {
		ui.Show(editing.Get, func() {
			in := ui.TextInput(draft)
			in.Placeholder(p.Placeholder).OnSubmit(commit)
			in.Label(p.Label).Style(s.Of(fieldStyle(p.FieldProps), s.MinWidth(120)))
			in.OnTextKey(func(k ui.TextKey) bool {
				if k.Key != ui.KeyEscape {
					return false
				}
				cancel()
				return true
			})
			in.OnFocus(func(focused bool) {
				if !focused && editing.Peek() {
					commit()
				}
			})
			if p.Disabled != nil {
				in.Disabled(p.Disabled)
			}
		}, func() {
			ui.Button(func() string {
				if text := value.Get(); text != "" {
					return text
				}
				return p.Placeholder
			}).Label(p.Label).OnClick(begin).Style(s.Of(
				s.Padding(myarc.PaddingY(p.Size), myarc.PaddingX(p.Size)),
				s.Radius(myarc.CornerRadius(p.Size)), s.Background(s.Transparent),
				s.Hover(s.Background(s.Palette.SurfaceHover)), myarc.FocusRing,
			))
		})
	})
}

// ExpandingSearchProps configures ExpandingSearch.
type ExpandingSearchProps struct {
	FieldProps
	Results  func() []string
	OnSubmit func(string)
	OnPick   func(string)
}

// ExpandingSearch is an icon that opens into a search field with filtered
// results beneath it. MyGo provides the input and conditional layout; the
// results binding is read only while the popup is mounted.
func ExpandingSearch(query *ui.Signal[string], p ExpandingSearchProps) ui.Element {
	open := ui.NewSignal(false)
	results := p.Results
	if results == nil {
		results = func() []string { return nil }
	}
	matches := func() []string {
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		if q == "" {
			return nil
		}
		var out []string
		for _, item := range results() {
			if strings.Contains(strings.ToLower(item), q) {
				out = append(out, item)
			}
		}
		return out
	}
	col := ui.Column().Style(s.Of(s.Gap(4)))
	col.Children(func() {
		ui.Show(open.Get, func() {
			in := ui.TextInput(query)
			in.Placeholder(p.Placeholder).Search()
			if p.OnSubmit != nil {
				in.OnSubmit(func() { p.OnSubmit(query.Peek()) })
			}
			in.Label(p.Label).Style(s.Of(fieldStyle(p.FieldProps), s.MinWidth(180)))
			ui.Show(func() bool { return len(matches()) > 0 }, func() {
				list := ui.Column().Style(s.Of(s.Padding(4), s.Gap(2), s.Radius(myarc.CornerRadius(myarc.SizeSM)),
					s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
				list.Children(func() {
					ui.For(func() []string { return matches() }, func(item string) string { return item }, func(item string) {
						ui.Button(item).Label("Choose " + item).OnClick(func() {
							query.Set(item)
							if p.OnPick != nil {
								p.OnPick(item)
							}
						}).Style(s.Of(s.Padding(5, 8), s.Background(s.Transparent),
							s.Hover(s.Background(s.Palette.SurfaceHover))))
					})
				})
			})
		}, func() {
			ui.Button("Search").Label(p.Label).OnClick(func() { open.Set(true) }).Style(s.Of(
				s.Padding(myarc.PaddingY(p.Size), myarc.PaddingX(p.Size)),
				s.Radius(myarc.CornerRadius(p.Size)), s.Background(s.Transparent),
				s.Hover(s.Background(s.Palette.SurfaceHover)), myarc.FocusRing,
			))
		})
	})
	return col
}

// RichTextFormat selects the serialization bound to a RichTextEditor.
type RichTextFormat uint8

const (
	// RichMarkdown binds Markdown text.
	RichMarkdown RichTextFormat = iota
	// RichHTML binds HTML, converted to and from Markdown for the editor.
	RichHTML
)

// RichTextEditorProps configures RichTextEditor.
type RichTextEditorProps struct {
	FieldProps
	Format    RichTextFormat
	MinHeight float32
	OnChange  func(string)
}

var (
	mdCodeRe      = regexp.MustCompile("`([^`]+)`")
	mdBoldRe      = regexp.MustCompile(`\*\*(.+?)\*\*`)
	mdItalicRe    = regexp.MustCompile(`\*(.+?)\*`)
	htmlHeadingRe = regexp.MustCompile(`(?i)<h([1-6])[^>]*>`)
	htmlHeadEndRe = regexp.MustCompile(`(?i)</h[1-6]>`)
	htmlListItem  = regexp.MustCompile(`(?i)<li>`)
	htmlListEnd   = regexp.MustCompile(`(?i)</li>`)
	htmlBold      = regexp.MustCompile(`(?i)</?strong>`)
	htmlItalic    = regexp.MustCompile(`(?i)</?em>`)
	htmlBreak     = regexp.MustCompile(`(?i)<br\s*/?>`)
	htmlTag       = regexp.MustCompile(`<[^>]+>`)
)

// RichTextEditor is a lightweight editor with a formatting toolbar and
// Markdown source. MyGo's TextArea supplies selection, undo and input
// methods; Arc's floating toolbar and slash menu are adapted to a fixed
// toolbar that inserts Markdown around the selection. The bound value is
// Markdown or HTML through MarkdownToHTML, with no extra dependency.
func RichTextEditor(value *ui.Signal[string], p RichTextEditorProps) ui.Element {
	source := ui.NewSignal("")
	lastValue := ""
	fromValue := func(v string) string {
		if p.Format == RichHTML {
			return HTMLToMarkdown(v)
		}
		return v
	}
	toValue := func(md string) string {
		if md == "" {
			return ""
		}
		if p.Format == RichHTML {
			return MarkdownToHTML(md)
		}
		return md
	}
	ui.Watch(value.Get, func(v, _ string) {
		if v == lastValue {
			return
		}
		lastValue = v
		if md := fromValue(v); md != source.Peek() {
			source.Set(md)
		}
	})
	ui.Watch(source.Get, func(md, _ string) {
		out := toValue(md)
		if out == lastValue {
			return
		}
		lastValue = out
		value.Set(out)
		if p.OnChange != nil {
			p.OnChange(out)
		}
	})

	var area *ui.TextAreaElement
	wrap := func(before, after string) {
		if area == nil {
			return
		}
		text := source.Peek()
		start, end := area.TextSelection()
		from, to := byteIndex(text, start), byteIndex(text, end)
		selected := text[from:to]
		source.Set(text[:from] + before + selected + after + text[to:])
		caret := runeCount(text[:from]) + runeCount(before+selected)
		area.SetTextSelection(caret, caret)
	}
	prefixLine := func(prefix string) {
		if area == nil {
			return
		}
		text := source.Peek()
		start, _ := area.TextSelection()
		at := byteIndex(text, start)
		line := strings.LastIndex(text[:at], "\n") + 1
		rest := text[line:]
		for _, old := range []string{"###### ", "##### ", "#### ", "### ", "## ", "# ", "- "} {
			if strings.HasPrefix(rest, old) {
				rest = strings.TrimPrefix(rest, old)
				break
			}
		}
		inserted := ""
		if prefix != "" && strings.HasPrefix(rest, prefix) {
			rest = strings.TrimPrefix(rest, prefix)
		} else if prefix != "" {
			inserted = prefix
			rest = prefix + rest
		}
		source.Set(text[:line] + rest)
		caret := runeCount(text[:line]) + runeCount(inserted)
		area.SetTextSelection(caret, caret)
	}
	tool := func(label, name string, run func()) ui.Element {
		return ui.Button(label).Label(name).OnClick(run).Style(s.Of(
			s.Padding(4, 8), s.Radius(5), s.Background(s.Transparent),
			s.Hover(s.Background(s.Palette.SurfaceHover)), myarc.FocusRing,
		))
	}

	return fieldShell(p.FieldProps, func() {
		col := ui.Column().Style(s.Of(s.Gap(6)))
		col.Children(func() {
			bar := ui.Row().Style(s.Of(s.Gap(3), s.Wrap(true)))
			bar.Children(func() {
				tool("B", "Bold", func() { wrap("**", "**") })
				tool("I", "Italic", func() { wrap("*", "*") })
				tool("Code", "Inline code", func() { wrap("`", "`") })
				tool("H2", "Heading 2", func() { prefixLine("## ") })
				tool("List", "Bulleted list", func() { prefixLine("- ") })
			})
			height := p.MinHeight
			if height <= 0 {
				height = 160
			}
			area = ui.TextArea(source)
			area.Placeholder(p.Placeholder).Label(p.Label).
				Style(s.Of(fieldStyle(p.FieldProps), s.MinHeight(height)))
			if p.Disabled != nil {
				area.Disabled(p.Disabled)
			}
		})
	})
}

func runeCount(text string) int { return len([]rune(text)) }

func byteIndex(text string, at int) int {
	if at <= 0 {
		return 0
	}
	n := 0
	for i := range text {
		if n == at {
			return i
		}
		n++
	}
	return len(text)
}

func inlineMarkdown(text string) string {
	out := html.EscapeString(text)
	out = mdCodeRe.ReplaceAllString(out, "<code>$1</code>")
	out = mdBoldRe.ReplaceAllString(out, "<strong>$1</strong>")
	return mdItalicRe.ReplaceAllString(out, "<em>$1</em>")
}

// MarkdownToHTML converts the editor's Markdown to HTML with the common
// blocks: paragraphs, headings, bullet lists, bold, italic and code.
func MarkdownToHTML(markdown string) string {
	var out strings.Builder
	inList := false
	closeList := func() {
		if inList {
			out.WriteString("</ul>\n")
			inList = false
		}
	}
	for _, line := range strings.Split(markdown, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			closeList()
			out.WriteString("<p></p>\n")
			continue
		}
		level := 0
		for level < len(line) && line[level] == '#' {
			level++
		}
		if level > 0 && level <= 6 && level < len(line) && line[level] == ' ' {
			closeList()
			fmt.Fprintf(&out, "<h%d>%s</h%d>\n", level, inlineMarkdown(line[level+1:]), level)
			continue
		}
		if strings.HasPrefix(trimmed, "- ") {
			if !inList {
				out.WriteString("<ul>\n")
				inList = true
			}
			fmt.Fprintf(&out, "<li>%s</li>\n", inlineMarkdown(strings.TrimSpace(trimmed[2:])))
			continue
		}
		closeList()
		fmt.Fprintf(&out, "<p>%s</p>\n", inlineMarkdown(trimmed))
	}
	closeList()
	return out.String()
}

// HTMLToMarkdown converts simple HTML into the editor's Markdown source.
// It is the inverse of MarkdownToHTML for the subset the toolbar produces.
func HTMLToMarkdown(document string) string {
	text := htmlBreak.ReplaceAllString(document, "\n")
	text = htmlHeadingRe.ReplaceAllStringFunc(text, func(tag string) string {
		match := htmlHeadingRe.FindStringSubmatch(tag)
		return "\n" + strings.Repeat("#", len(match[1])) + " "
	})
	text = htmlHeadEndRe.ReplaceAllString(text, "\n")
	text = htmlListItem.ReplaceAllString(text, "- ")
	text = htmlListEnd.ReplaceAllString(text, "\n")
	text = htmlBold.ReplaceAllString(text, "**")
	text = htmlItalic.ReplaceAllString(text, "*")
	text = htmlTag.ReplaceAllString(text, "")
	return strings.Trim(html.UnescapeString(text), "\n")
}
