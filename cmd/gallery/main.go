// Command gallery opens a native window showing the implemented MyArc
// components with live signal bindings.
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

var page = s.Of(
	s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(14),
	s.Background(s.Palette.Background),
)

func section(title string, body func()) {
	ui.Text(title).Style(s.FontSize(16), s.FontWeight(s.Semibold))
	body()
	myarc.Separator()
}

func view() {
	count := ui.NewSignal(0)
	query := ui.NewSignal("")
	agreed := ui.NewSignal(false)
	mode := ui.NewSignal(0)
	ui.Column().Style(page).Children(func() {
		section("Buttons", func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				myarc.Button("Increment", myarc.ButtonProps{
					Variant: myarc.VariantDefault,
					OnClick: func() { count.Update(func(n int) int { return n + 1 }) },
				})
				myarc.Button("Secondary", myarc.ButtonProps{Variant: myarc.VariantSecondary})
				myarc.Button("Outline", myarc.ButtonProps{Variant: myarc.VariantOutline})
				myarc.Button("Ghost", myarc.ButtonProps{Variant: myarc.VariantGhost})
				myarc.Button("Danger", myarc.ButtonProps{Variant: myarc.VariantDestructive})
			})
			ui.Textf("Clicked %d times", count)
		})
		section("Fields", func() {
			myarc.Input(query, myarc.InputProps{Label: "Search", Placeholder: "Type here"})
			myarc.SearchField(ui.NewSignal(""), myarc.InputProps{Label: "Clear me", Placeholder: "Search"})
		})
		section("Choices", func() {
			myarc.Checkbox(agreed, "I agree", myarc.ChoiceProps{})
			myarc.Switch(ui.NewSignal(true), "Enabled", myarc.ChoiceProps{})
			myarc.SegmentedControl(mode, "List", "Grid")
		})
		section("Display and feedback", func() {
			ui.Row().Style(s.Gap(8)).Children(func() {
				myarc.Badge("Default", myarc.VariantDefault)
				myarc.Badge("Outline", myarc.VariantOutline)
				myarc.Kbd("⌘K")
			})
			myarc.Alert("Saved", "Your changes are available on this device.", myarc.VariantDefault)
			myarc.Progress(0.6)
			myarc.Card("Card", func() { ui.Text("A surface for related content.") })
			myarc.EmptyState("Nothing here", "Try a different filter.", nil)
		})
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "MyArc Gallery", Width: 720, Height: 720, Content: ui.View(view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
