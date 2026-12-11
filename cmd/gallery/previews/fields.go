package previews

import (
	"slices"

	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
	"github.com/zhining99/mygo-agent-component/components/fields"
)

func init() {
	add("combobox", previewFieldsCombobox)
	add("expanding-search", previewFieldsExpandingSearch)
	add("file-dropzone", previewFieldsFileDropzone)
	add("inline-edit", previewFieldsInlineEdit)
	add("input", previewFieldsInput)
	add("mention-input", previewFieldsMentionInput)
	add("money-input", previewFieldsMoneyInput)
	add("multi-select", previewFieldsMultiSelect)
	add("number-field", previewFieldsNumberField)
	add("password-field", previewFieldsPasswordField)
	add("password-strength", previewFieldsPasswordStrength)
	add("phone-input", previewFieldsPhoneInput)
	add("rich-text-editor", previewFieldsRichTextEditor)
	add("scrub-input", previewFieldsScrubInput)
	add("search-field", previewFieldsSearchField)
	add("select", previewFieldsSelect)
	add("shortcut-recorder", previewFieldsShortcutRecorder)
	add("signature-pad", previewFieldsSignaturePad)
	add("tag-input", previewFieldsTagInput)
	add("textarea", previewFieldsTextarea)
}

func previewFieldsCombobox() {
	font := ui.NewSignal("Inter")
	fields.ComboBox(font, fields.ComboBoxProps{
		FieldProps: fields.FieldProps{Label: "Font", Placeholder: "Choose a font"},
		Options:    func() []string { return []string{"Inter", "Serif", "Mono", "System"} },
	})
}

func previewFieldsExpandingSearch() {
	query := ui.NewSignal("")
	fields.ExpandingSearch(query, fields.ExpandingSearchProps{
		FieldProps: fields.FieldProps{Label: "Find"},
		Results:    func() []string { return []string{"Alpha", "Beta", "Gamma"} },
	})
}

func previewFieldsFileDropzone() {
	files := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	fields.FileDropzone(files, fields.FileDropzoneProps{
		Label: "Documents", Hint: "Drop files here", Height: 40, Multiple: true,
	})
}

func previewFieldsInlineEdit() {
	name := ui.NewSignal("Project Aurora")
	fields.InlineEdit(name, fields.InlineEditProps{
		FieldProps: fields.FieldProps{Label: "Project"},
	})
}

func previewFieldsInput() {
	myarc.Input(ui.NewSignal("Ada Lovelace"), myarc.InputProps{
		Label: "Name", Placeholder: "Your name",
	})
}

func previewFieldsMentionInput() {
	text := ui.NewSignal("")
	fields.MentionInput(text, fields.MentionInputProps{
		FieldProps: fields.FieldProps{Label: "Message", Placeholder: "Mention a teammate"},
		People:     []string{"Ada", "Bob"},
		Channels:   []string{"design", "general"},
	})
}

func previewFieldsMoneyInput() {
	amount := ui.NewSignal("1234.50")
	fields.MoneyInput(amount, fields.MoneyInputProps{
		FieldProps: fields.FieldProps{Label: "Amount"},
		Currency:   "$", Step: "0.01",
	})
}

func previewFieldsMultiSelect() {
	labels := ui.NewSignalFunc([]string{"Bug"}, slices.Equal[[]string])
	fields.MultiSelect(labels, fields.MultiSelectProps{
		FieldProps: fields.FieldProps{Label: "Labels"},
		Options:    func() []string { return []string{"Bug", "Docs", "Design"} },
	})
}

func previewFieldsNumberField() {
	copies := ui.NewSignal(3.0)
	fields.NumberField(copies, fields.NumberFieldProps{
		FieldProps: fields.FieldProps{Label: "Copies"},
		Min:        1, Max: 10, Step: 1,
	})
}

func previewFieldsPasswordField() {
	password := ui.NewSignal("")
	fields.PasswordField(password, fields.PasswordFieldProps{
		FieldProps: fields.FieldProps{Label: "Password", Placeholder: "Enter password"},
	})
}

func previewFieldsPasswordStrength() {
	password := ui.NewSignal("Str0ng!Password")
	fields.PasswordStrength(password, fields.PasswordStrengthProps{
		FieldProps: fields.FieldProps{Label: "New password"},
	})
}

func previewFieldsPhoneInput() {
	phone := ui.NewSignal("")
	fields.PhoneInput(phone, fields.PhoneInputProps{
		FieldProps: fields.FieldProps{Label: "Phone", Placeholder: "415 555 2671"},
	})
}

func previewFieldsRichTextEditor() {
	body := ui.NewSignal("A short **note**")
	fields.RichTextEditor(body, fields.RichTextEditorProps{
		FieldProps: fields.FieldProps{Label: "Notes"},
		Format:     fields.RichMarkdown,
		MinHeight:  40,
	})
}

func previewFieldsScrubInput() {
	width := ui.NewSignal(42.0)
	fields.ScrubInput(width, fields.ScrubInputProps{
		FieldProps: fields.FieldProps{Label: "Width"},
		Min:        0, Max: 100, Step: 1, Unit: "px", Pixels: 120,
	})
}

func previewFieldsSearchField() {
	myarc.SearchField(ui.NewSignal(""), myarc.InputProps{
		Label: "Search", Placeholder: "Search components",
	})
}

func previewFieldsSelect() {
	plan := ui.NewSignal("Pro")
	fields.Select(plan, fields.SelectProps{
		FieldProps: fields.FieldProps{Label: "Plan"},
		Options:    func() []string { return []string{"Free", "Pro", "Team"} },
	})
}

func previewFieldsShortcutRecorder() {
	shortcut := ui.NewSignal(ui.KeyShortcut{})
	fields.ShortcutRecorder(shortcut, fields.ShortcutRecorderProps{
		FieldProps: fields.FieldProps{Label: "Shortcut"},
	})
}

func previewFieldsSignaturePad() {
	strokes := ui.NewSignalFunc[[]fields.SignatureStroke](nil,
		func(a, b []fields.SignatureStroke) bool { return false })
	fields.SignaturePad(strokes, fields.SignaturePadProps{
		Label: "Signature", Height: 36,
	})
}

func previewFieldsTagInput() {
	tags := ui.NewSignalFunc([]string{"go", "mygo"}, slices.Equal[[]string])
	fields.TagInput(tags, fields.TagInputProps{
		FieldProps: fields.FieldProps{Label: "Tags"}, Max: 5,
	})
}

func previewFieldsTextarea() {
	myarc.Textarea(ui.NewSignal("Short note"), myarc.InputProps{
		Label: "Description", Placeholder: "Add details",
	})
}
