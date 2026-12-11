package previews

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
	"github.com/zhining99/mygo-agent-component/components/feedback"
)

func init() {
	add("alert", previewAlert)
	add("announcement-bar", previewAnnouncementBar)
	add("cookie-consent", previewCookieConsent)
	add("countdown", previewCountdown)
	add("onboarding-checklist", previewOnboardingChecklist)
	add("progress", previewProgress)
	add("skeleton", previewSkeleton)
	add("stepper", previewStepper)
	add("toast", previewToast)
	add("toast-stack", previewToastStack)
	add("usage-meter", previewUsageMeter)
}

func previewAlert() {
	myarc.Alert("Heads up", "Your trial ends in three days.", myarc.VariantDefault)
}

func previewAnnouncementBar() {
	feedback.AnnouncementBar(feedback.AnnouncementBarProps{
		Messages: []feedback.Announcement{
			{ID: "beta", Message: "Workflows are now in beta."},
			{
				ID:             "offer",
				Message:        "Launch offer ends soon.",
				CountdownTo:    time.Now().Add(2 * time.Hour),
				CountdownLabel: "Ends in",
			},
		},
		Interval:    8 * time.Second,
		AutoPlay:    func() bool { return true },
		Dismissible: true,
	})
}

func previewCookieConsent() {
	choice := ui.NewSignalFunc[map[string]bool](nil, nil)
	feedback.CookieConsent(feedback.CookieConsentProps{
		Categories: []feedback.CookieCategory{
			{ID: "necessary", Label: "Necessary", Required: true},
			{ID: "analytics", Label: "Analytics", Description: "Helps us improve the workspace."},
		},
		Value: choice,
	})
}

func previewCountdown() {
	ui.Row().Style(s.Of(s.Gap(10), s.Align(s.Center))).Children(func() {
		ui.Text("Launch in").Style(s.FontSize(12), myarc.MutedStyle)
		feedback.Countdown(feedback.CountdownProps{
			Target:  time.Now().Add(12*time.Minute + 40*time.Second),
			Units:   []feedback.CountdownUnit{feedback.UnitMinutes, feedback.UnitSeconds},
			Variant: feedback.CountdownCompact,
			Label:   "Launch in",
		})
	})
}

func previewOnboardingChecklist() {
	hidden := ui.NewSignal(false)
	feedback.OnboardingChecklist(feedback.OnboardingChecklistProps{
		Title:     "Set up your workspace",
		DoneTitle: "Workspace ready",
		Hidden:    hidden,
		Steps: []feedback.OnboardingStep{
			{ID: "invite", Title: "Invite a teammate"},
		},
	})
}

func previewProgress() {
	value := ui.NewSignal(0.35)
	ui.Row().Style(s.Of(s.Gap(10), s.Align(s.Center), s.Wrap(true))).Children(func() {
		myarc.Progress(value.Get).Style(s.Width(200))
		ui.Text(func() string { return fmt.Sprintf("%d%%", int(value.Get()*100)) }).
			Style(s.FontSize(12), myarc.MutedStyle)
		myarc.GhostButton("Advance", myarc.ButtonProps{Size: myarc.SizeSM, OnClick: func() {
			value.Update(func(v float64) float64 { return min(v+0.2, 1) })
		}})
	})
}

func previewSkeleton() {
	ui.Row().Style(s.Of(s.Gap(12), s.Align(s.Center))).Children(func() {
		ui.Column().Style(s.Of(s.Gap(8), s.Grow(1))).Children(func() {
			ui.Text("Loading workspace…").Style(s.FontSize(12), myarc.MutedStyle)
			myarc.Skeleton(180, 12)
			myarc.Skeleton(140, 10)
		})
		myarc.Skeleton(36, 36)
	})
}

func previewStepper() {
	current := ui.NewSignal(1)
	steps := []feedback.StepDef{
		{Label: "Cart", Description: "Review items"},
		{Label: "Shipping", Description: "Choose an address"},
		{Label: "Payment", Description: "Confirm details"},
	}
	ui.Row().Style(s.Of(s.Gap(12), s.Align(s.Center), s.Wrap(true))).Children(func() {
		feedback.Stepper(feedback.StepperProps{
			Steps:        steps,
			Current:      current,
			Details:      feedback.StepperCurrentOnly,
			Label:        "Checkout progress",
			OnStepSelect: func(i int) { current.Set(i) },
		})
		myarc.GhostButton("Next step", myarc.ButtonProps{Size: myarc.SizeSM, OnClick: func() {
			current.Update(func(i int) int { return min(i+1, len(steps)) })
		}})
	})
}

func previewToast() {
	myarc.Button("Show toast", myarc.ButtonProps{Size: myarc.SizeSM, OnClick: func() {
		feedback.Toast("Saved", feedback.ToastProps{
			Description: "Your changes are live.",
			Duration:    4 * time.Second,
		})
	}})
}

func previewToastStack() {
	queue := feedback.NewToastQueue(3)
	ui.Row().Style(s.Of(s.Gap(8), s.Align(s.Center), s.Wrap(true))).Children(func() {
		feedback.ToastStack(queue, feedback.ToastStackProps{
			Label:    "Updates",
			Position: feedback.ToastBottomRight,
			Visible:  2,
		})
		myarc.Button("Queue update", myarc.ButtonProps{Size: myarc.SizeSM, OnClick: func() {
			queue.Put(feedback.StackToast{
				Title:       "Sync complete",
				Description: "Three files uploaded.",
				Kind:        feedback.ToastSuccess,
				Duration:    8 * time.Second,
			})
		}})
		myarc.GhostButton("Queue warning", myarc.ButtonProps{Size: myarc.SizeSM, OnClick: func() {
			queue.Put(feedback.StackToast{
				Title:    "Storage almost full",
				Kind:     feedback.ToastWarning,
				Duration: 8 * time.Second,
			})
		}})
	})
}

func previewUsageMeter() {
	extra := ui.NewSignal(0)
	ui.Row().Style(s.Of(s.Gap(10), s.Align(s.Start), s.Wrap(true))).Children(func() {
		ui.Box().Style(s.Width(280)).Children(func() {
			feedback.UsageMeter(feedback.UsageMeterProps{
				Label: "Workspace storage",
				Limit: func() float64 { return 10 },
				Segments: func() []feedback.UsageSegment {
					return []feedback.UsageSegment{
						{ID: "files", Label: "Files", Value: 4 + float64(extra.Get())},
						{ID: "media", Label: "Media", Value: 3.5},
					}
				},
				Unit:     " GB",
				Decimals: 1,
				WarnAt:   0.7,
			})
		})
		myarc.GhostButton("Add usage", myarc.ButtonProps{Size: myarc.SizeSM, OnClick: func() {
			extra.Update(func(n int) int { return min(n+1, 5) })
		}})
	})
}
