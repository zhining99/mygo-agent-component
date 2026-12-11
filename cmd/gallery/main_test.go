package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestGallerySearchAndDetail(t *testing.T) {
	tt := ui.NewTester(view, 1180, 760)
	defer tt.Close()

	if !tt.HasText("143 / 143 项") {
		t.Fatalf("initial count missing from %q", tt.Texts())
	}
	if err := tt.Focus("搜索组件或符号"); err != nil {
		t.Fatal(err)
	}
	tt.Type("segmented-control")
	if !tt.HasText("1 / 143 项") {
		t.Fatalf("filtered count missing from %q", tt.Texts())
	}
	if err := tt.Click("详情"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("SegmentedControl") {
		t.Errorf("detail symbol missing from %q", tt.Texts())
	}
	if !tt.HasText("import myarc") {
		t.Errorf("detail import missing from %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestGalleryCategoryFilter(t *testing.T) {
	tt := ui.NewTester(view, 1180, 760)
	defer tt.Close()

	if err := tt.Click("页面块"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("22 / 143 项") {
		t.Fatalf("block count missing from %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
