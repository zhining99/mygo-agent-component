package previews

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
	"github.com/zhining99/mygo-agent-component/components/disclosure"
)

func init() {
	add("accordion", previewAccordion)
	add("bottom-sheet", previewBottomSheet)
	add("breadcrumb", previewBreadcrumb)
	add("dialog", previewDialog)
	add("drawer", previewDrawer)
	add("expandable-card", previewExpandableCard)
	add("expandable-text", previewExpandableText)
	add("hover-card", previewHoverCard)
	add("popover", previewPopover)
	add("resizable-panels", previewResizablePanels)
	add("scroll-area", previewScrollArea)
	add("tabs", previewTabs)
	add("tooltip", previewTooltip)
}

func previewAccordion() {
	general := ui.NewSignal(false)
	privacy := ui.NewSignal(false)
	disclosure.Accordion(
		disclosure.AccordionItem{
			Title: "General", Open: general,
			Content: func() { ui.Text("Account and display settings") },
		},
		disclosure.AccordionItem{
			Title: "Privacy", Open: privacy,
			Content: func() { ui.Text("Visibility and data controls") },
		},
	)
}

func previewBottomSheet() {
	open := ui.NewSignal(false)
	myarc.Button("Open sheet", myarc.ButtonProps{
		Variant: myarc.VariantOutline,
		Size:    myarc.SizeSM,
		OnClick: func() { open.Set(true) },
	})
	disclosure.BottomSheet(open, disclosure.BottomSheetProps{
		Title:      "Share",
		PeekHeight: 200,
		Content:    func() { ui.Text("Copy a link or invite a teammate") },
	})
}

func previewBreadcrumb() {
	crumbs := []string{"Home", "Projects", "Board"}
	picked := ui.NewSignal("Board")
	ui.Row().Style(s.Of(s.Align(s.Center), s.Gap(8))).Children(func() {
		disclosure.Breadcrumb(crumbs, func(i int) { picked.Set(crumbs[i]) })
		ui.Text(func() string { return "Selected: " + picked.Get() }).Style(myarc.MutedStyle)
	})
}

func previewDialog() {
	open := ui.NewSignal(false)
	myarc.Button("Open dialog", myarc.ButtonProps{
		Variant: myarc.VariantOutline,
		Size:    myarc.SizeSM,
		OnClick: func() { open.Set(true) },
	})
	disclosure.Dialog(open, disclosure.DialogProps{
		Title:       "Rename file",
		Description: "Give the file a new name.",
		Width:       380,
		Content:     func() { ui.Text("budget-2026.csv") },
		Actions: func() {
			myarc.GhostButton("Cancel", myarc.ButtonProps{OnClick: func() { open.Set(false) }})
			myarc.SubmitButton("Save", myarc.ButtonProps{OnClick: func() { open.Set(false) }})
		},
	})
}

func previewDrawer() {
	open := ui.NewSignal(false)
	myarc.Button("Open drawer", myarc.ButtonProps{
		Variant: myarc.VariantOutline,
		Size:    myarc.SizeSM,
		OnClick: func() { open.Set(true) },
	})
	disclosure.Drawer(open, disclosure.DrawerProps{
		Side:  disclosure.DrawerEnd,
		Title: "Filters",
		Body:  func() { ui.Text("Sort by date") },
		Actions: func() {
			myarc.SubmitButton("Apply", myarc.ButtonProps{OnClick: func() { open.Set(false) }})
		},
	})
}

func previewExpandableCard() {
	open := ui.NewSignal(false)
	disclosure.ExpandableCard("Order #42", open, disclosure.ExpandableCardProps{
		Subtitle: "3 items",
		Content:  func() { ui.Text("Shipped 12 June") },
	})
}

func previewExpandableText() {
	expanded := ui.NewSignal(false)
	disclosure.ExpandableText(strings.Repeat("A long note that keeps going past the clamp. ", 8),
		disclosure.ExpandableTextProps{
			MaxLines: 2,
			MaxWidth: 300,
			Expanded: expanded,
		})
}

func previewHoverCard() {
	trigger := myarc.Button("Ada", myarc.ButtonProps{
		Variant: myarc.VariantOutline,
		Size:    myarc.SizeSM,
	})
	disclosure.HoverCard(trigger, disclosure.HoverCardProps{
		Title: "Ada Lovelace",
		Content: func() {
			ui.Text("Engineer · Analytics").Style(myarc.MutedStyle)
		},
	})
}

func previewPopover() {
	open := ui.NewSignal(false)
	anchor := myarc.Button("Options", myarc.ButtonProps{
		Variant: myarc.VariantOutline,
		Size:    myarc.SizeSM,
		OnClick: func() { open.Set(!open.Peek()) },
	})
	disclosure.Popover(anchor, open, func() {
		ui.Text("Quick actions").Style(s.FontWeight(s.Semibold))
		myarc.GhostButton("Duplicate", myarc.ButtonProps{
			Size:    myarc.SizeSM,
			OnClick: func() { open.Set(false) },
		})
	}, disclosure.PopoverProps{Side: ui.SideBottom, Width: 180})
}

func previewResizablePanels() {
	width := ui.NewSignal(float32(120))
	panel := disclosure.ResizablePanels(width,
		func() { ui.Text("Navigation") },
		func() { ui.Text("Details") },
		disclosure.PanelsProps{Gap: 8, Reset: 120},
	)
	panel.Style(s.Height(76), s.MinHeight(76), s.MaxHeight(76))
}

func previewScrollArea() {
	disclosure.ScrollArea(func() {
		for i := range 10 {
			ui.Textf("Activity row %d", i)
		}
	}, disclosure.ScrollAreaProps{Height: 76})
}

func previewTabs() {
	selected := ui.NewSignal(0)
	labels := []string{"Overview", "Activity", "Settings"}
	myarc.Tabs(selected, labels...)
	ui.Text(func() string { return labels[selected.Get()] + " panel" }).Style(s.Of(myarc.MutedStyle, s.PaddingTop(6)))
}

func previewTooltip() {
	save := myarc.Button("Save", myarc.ButtonProps{
		Variant: myarc.VariantOutline,
		Size:    myarc.SizeSM,
	})
	disclosure.Tooltip(save, "Save the current document")
}
