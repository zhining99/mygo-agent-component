package myarc_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
)

func TestButtonUpdatesSignal(t *testing.T) {
	count := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Textf("%d", count)
		myarc.Button("Increment", myarc.ButtonProps{
			Variant: myarc.VariantDefault,
			OnClick: func() { count.Update(func(n int) int { return n + 1 }) },
		})
	}, 320, 240)
	defer tt.Close()

	if err := tt.Click("Increment"); err != nil {
		t.Fatal(err)
	}
	if got := count.Peek(); got != 1 {
		t.Fatalf("count = %d, want 1", got)
	}
	if !tt.HasText("1") {
		t.Errorf("texts = %q, want 1", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestDisabledAndLoadingBindingsFollowSignals(t *testing.T) {
	loading := ui.NewSignal(true)
	clicked := false
	tt := ui.NewTester(func() {
		myarc.Button("Save", myarc.ButtonProps{
			Loading: loading.Get,
			OnClick: func() { clicked = true },
		})
	}, 320, 240)
	defer tt.Close()

	if err := tt.Click("Save"); err != nil {
		t.Fatalf("click while loading: %v", err)
	}
	if clicked {
		t.Error("handler ran while loading")
	}
	loading.Set(false)
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("button should be clickable after loading: %v", err)
	}
	if !clicked {
		t.Error("handler did not run after loading")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestInputBindsAndClears(t *testing.T) {
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		myarc.SearchField(value, myarc.InputProps{Label: "Query", Placeholder: "Search"})
	}, 360, 240)
	defer tt.Close()

	if err := tt.Focus("Query"); err != nil {
		t.Fatal(err)
	}
	tt.Type("go")
	if got := value.Peek(); got != "go" {
		t.Fatalf("value = %q, want go", got)
	}
	if err := tt.Click("Clear search"); err != nil {
		t.Fatal(err)
	}
	if got := value.Peek(); got != "" {
		t.Fatalf("value after clear = %q, want empty", got)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestCheckboxTogglesSignal(t *testing.T) {
	checked := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		myarc.Checkbox(checked, "Agree", myarc.ChoiceProps{})
	}, 320, 240)
	defer tt.Close()

	if err := tt.Click("Agree"); err != nil {
		t.Fatal(err)
	}
	if !checked.Peek() {
		t.Error("checkbox did not set its signal")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
