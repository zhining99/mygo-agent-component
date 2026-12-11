package fields_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	f "github.com/zhining99/mygo-agent-component/components/fields"
)

func mount(t *testing.T, view func(), check func(*ui.Tester)) {
	t.Helper()
	tt := ui.NewTester(view, 800, 620)
	t.Cleanup(tt.Close)
	check(tt)
	if reads := tt.Untracked(); len(reads) > 0 {
		t.Errorf("untracked reads: %v", reads)
	}
}

func TestChoiceInputs(t *testing.T) {
	t.Run("select", func(t *testing.T) {
		choice := ui.NewSignal("Free")
		mount(t, func() {
			f.Select(choice, f.SelectProps{
				FieldProps: f.FieldProps{Label: "Plan"},
				Options:    func() []string { return []string{"Free", "Pro"} },
			})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Plan"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Pro"); err != nil {
				t.Fatal(err)
			}
			if got := choice.Peek(); got != "Pro" {
				t.Fatalf("choice = %q, want Pro", got)
			}
		})
	})

	t.Run("combobox", func(t *testing.T) {
		choice := ui.NewSignal("")
		mount(t, func() {
			f.ComboBox(choice, f.ComboBoxProps{
				FieldProps: f.FieldProps{Label: "Font"},
				Options:    func() []string { return []string{"Inter", "Serif"} },
			})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Font"); err != nil {
				t.Fatal(err)
			}
			tt.Type("Ser")
			if err := tt.Click("Serif"); err != nil {
				t.Fatal(err)
			}
			if got := choice.Peek(); got != "Serif" {
				t.Fatalf("choice = %q, want Serif", got)
			}
		})
	})

	t.Run("multi-select", func(t *testing.T) {
		labels := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
		mount(t, func() {
			f.MultiSelect(labels, f.MultiSelectProps{
				FieldProps: f.FieldProps{Label: "Labels"},
				Options:    func() []string { return []string{"Bug", "Docs"} },
			})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Labels"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Bug"); err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(labels.Peek(), "Bug") {
				t.Fatalf("labels = %v, want Bug", labels.Peek())
			}
		})
	})

	t.Run("skip-input", func(t *testing.T) {
		current := ui.NewSignal(4)
		mount(t, func() {
			f.SkipInput(current, f.SkipInputProps{
				FieldProps: f.FieldProps{Label: "Jump"},
				Max:        func() int { return 10 },
			})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Jump"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("7")
			tt.Key(0, ui.KeyEnter)
			if got := current.Peek(); got != 6 {
				t.Fatalf("current = %d, want 6", got)
			}
		})
	})
}

func TestNumericInputs(t *testing.T) {
	t.Run("number-field", func(t *testing.T) {
		value := ui.NewSignal(1.0)
		mount(t, func() {
			f.NumberField(value, f.NumberFieldProps{
				FieldProps: f.FieldProps{Label: "Copies"},
				Min:        1, Max: 10, Step: 1,
			})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Increase"); err != nil {
				t.Fatal(err)
			}
			if got := value.Peek(); got != 2 {
				t.Fatalf("value = %v, want 2", got)
			}
		})
	})

	t.Run("money-input", func(t *testing.T) {
		amount := ui.NewSignal("1.00")
		mount(t, func() {
			f.MoneyInput(amount, f.MoneyInputProps{
				FieldProps: f.FieldProps{Label: "Amount"},
				Currency:   "$", Step: "0.01",
			})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Increase"); err != nil {
				t.Fatal(err)
			}
			if got := amount.Peek(); got != "1.01" {
				t.Fatalf("amount = %q, want 1.01", got)
			}
			cents, err := f.MoneyCents("1,234.50")
			if err != nil || cents != 123450 {
				t.Fatalf("MoneyCents = %d, %v", cents, err)
			}
		})
	})

	t.Run("phone-input", func(t *testing.T) {
		phone := ui.NewSignal("")
		mount(t, func() {
			f.PhoneInput(phone, f.PhoneInputProps{FieldProps: f.FieldProps{Label: "Phone"}})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Phone"); err != nil {
				t.Fatal(err)
			}
			tt.Type("4155552671")
			if got := phone.Peek(); got != "+14155552671" {
				t.Fatalf("phone = %q, want +14155552671", got)
			}
		})
	})

	t.Run("scrub-input", func(t *testing.T) {
		value := ui.NewSignal(5.0)
		mount(t, func() {
			f.ScrubInput(value, f.ScrubInputProps{
				FieldProps: f.FieldProps{Label: "Width"},
				Min:        0, Max: 100, Step: 1,
			})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Increase"); err != nil {
				t.Fatal(err)
			}
			if got := value.Peek(); got != 6 {
				t.Fatalf("value = %v, want 6", got)
			}
		})
	})
}

func TestTextInputs(t *testing.T) {
	t.Run("password-field", func(t *testing.T) {
		password := ui.NewSignal("")
		mount(t, func() {
			f.PasswordField(password, f.PasswordFieldProps{FieldProps: f.FieldProps{Label: "Password"}})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Password"); err != nil {
				t.Fatal(err)
			}
			tt.Type("secret")
			if got := password.Peek(); got != "secret" {
				t.Fatalf("password = %q", got)
			}
			if err := tt.Click("Show"); err != nil {
				t.Fatal(err)
			}
			if !tt.HasText("Hide") {
				t.Fatalf("texts = %q, want Hide", tt.Texts())
			}
		})
	})

	t.Run("password-strength", func(t *testing.T) {
		password := ui.NewSignal("")
		mount(t, func() {
			f.PasswordStrength(password, f.PasswordStrengthProps{})
		}, func(tt *ui.Tester) {
			password.Set("Short1!")
			tt.Frame()
			if !tt.HasText("Strength: Weak") {
				t.Fatalf("texts = %q", tt.Texts())
			}
			password.Set("Str0ng!Password")
			tt.Frame()
			if !tt.HasText("Strength: Strong") {
				t.Fatalf("texts = %q", tt.Texts())
			}
		})
	})

	t.Run("tag-input", func(t *testing.T) {
		tags := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
		mount(t, func() {
			f.TagInput(tags, f.TagInputProps{FieldProps: f.FieldProps{Label: "Tags"}})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Tags"); err != nil {
				t.Fatal(err)
			}
			tt.Type("go")
			tt.Key(0, ui.KeyEnter)
			if !slices.Contains(tags.Peek(), "go") {
				t.Fatalf("tags = %v", tags.Peek())
			}
			if err := tt.Click("Remove go"); err != nil {
				t.Fatal(err)
			}
			if len(tags.Peek()) != 0 {
				t.Fatalf("tags = %v, want empty", tags.Peek())
			}
		})
	})

	t.Run("mention-input", func(t *testing.T) {
		text := ui.NewSignal("@")
		mount(t, func() {
			f.MentionInput(text, f.MentionInputProps{
				FieldProps: f.FieldProps{Label: "Message"},
				People:     []string{"Ada", "Bob"},
			})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Message"); err != nil {
				t.Fatal(err)
			}
			tt.Type("A")
			if err := tt.Click("Insert @Ada"); err != nil {
				t.Fatal(err)
			}
			if got := text.Peek(); got != "@Ada " {
				t.Fatalf("text = %q, want @Ada ", got)
			}
		})
	})

	t.Run("inline-edit", func(t *testing.T) {
		name := ui.NewSignal("Old")
		mount(t, func() {
			f.InlineEdit(name, f.InlineEditProps{FieldProps: f.FieldProps{Label: "Name"}})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Name"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Name"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("New")
			tt.Key(0, ui.KeyEnter)
			if got := name.Peek(); got != "New" {
				t.Fatalf("name = %q, want New", got)
			}
		})
	})

	t.Run("expanding-search", func(t *testing.T) {
		query := ui.NewSignal("")
		mount(t, func() {
			f.ExpandingSearch(query, f.ExpandingSearchProps{
				FieldProps: f.FieldProps{Label: "Find"},
				Results:    func() []string { return []string{"Alpha", "Beta"} },
			})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Find"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("Find"); err != nil {
				t.Fatal(err)
			}
			tt.Type("Alp")
			if err := tt.Click("Choose Alpha"); err != nil {
				t.Fatal(err)
			}
			if got := query.Peek(); got != "Alpha" {
				t.Fatalf("query = %q, want Alpha", got)
			}
		})
	})

	t.Run("rich-text-editor", func(t *testing.T) {
		body := ui.NewSignal("")
		mount(t, func() {
			f.RichTextEditor(body, f.RichTextEditorProps{
				FieldProps: f.FieldProps{Label: "Body"},
			})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Bold"); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(body.Peek(), "**") {
				t.Fatalf("body = %q, want Markdown bold markers", body.Peek())
			}
			if html := f.MarkdownToHTML("**hi**"); !strings.Contains(html, "<strong>hi</strong>") {
				t.Fatalf("HTML = %q", html)
			}
		})
	})
}

func TestInputArtifacts(t *testing.T) {
	t.Run("shortcut-recorder", func(t *testing.T) {
		shortcut := ui.NewSignal(ui.KeyShortcut{})
		mount(t, func() {
			f.ShortcutRecorder(shortcut, f.ShortcutRecorderProps{
				FieldProps: f.FieldProps{Label: "Toggle"},
			})
		}, func(tt *ui.Tester) {
			if err := tt.Click("Toggle"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Ctrl, ui.KeyK)
			if got := shortcut.Peek().Key; got != ui.KeyK {
				t.Fatalf("shortcut key = %v, want K", got)
			}
		})
	})

	t.Run("file-dropzone", func(t *testing.T) {
		files := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
		mount(t, func() {
			f.FileDropzone(files, f.FileDropzoneProps{
				Label: "Documents", Hint: "Drop files here", Multiple: true,
			})
		}, func(tt *ui.Tester) {
			r, ok := tt.Find("Drop files here")
			if !ok {
				t.Fatal("drop zone not found")
			}
			if !tt.DropFiles(r.Center(), "a.txt", "b.txt") {
				t.Fatal("drop was not accepted")
			}
			if got := files.Peek(); !slices.Equal(got, []string{"a.txt", "b.txt"}) {
				t.Fatalf("files = %v", got)
			}
		})
	})

	t.Run("signature-pad", func(t *testing.T) {
		strokes := ui.NewSignalFunc[[]f.SignatureStroke](nil, func(a, b []f.SignatureStroke) bool { return false })
		mount(t, func() {
			f.SignaturePad(strokes, f.SignaturePadProps{Label: "Signature"})
		}, func(tt *ui.Tester) {
			r, ok := tt.Find("Signature pad")
			if !ok {
				t.Fatal("signature pad not found")
			}
			start := ui.Point{X: r.X + r.W/3, Y: r.Y + r.H/2}
			end := ui.Point{X: r.X + 2*r.W/3, Y: r.Y + r.H/2}
			tt.MoveTo(start)
			tt.PressButton(start, 0, 1)
			tt.MoveTo(end)
			tt.ReleaseButton(end, 0)
			if got := len(strokes.Peek()); got != 1 {
				t.Fatalf("strokes = %d, want 1", got)
			}
			if err := tt.Click("Undo last stroke"); err != nil {
				t.Fatal(err)
			}
			if got := len(strokes.Peek()); got != 0 {
				t.Fatalf("strokes after undo = %d, want 0", got)
			}
			if svg := f.SignatureSVG([]f.SignatureStroke{{Points: []f.SignaturePoint{{X: 1, Y: 2, Width: 2}}}}, 100, 50); !strings.Contains(svg, "<svg") {
				t.Fatalf("SignatureSVG = %q", svg)
			}
		})
	})
}
