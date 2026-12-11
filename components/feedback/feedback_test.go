package feedback_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	myarc "github.com/zhining99/mygo-agent-component"
	"github.com/zhining99/mygo-agent-component/components/feedback"
)

func checkUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if reads := tt.Untracked(); len(reads) > 0 {
		t.Errorf("untracked reads: %v", reads)
	}
}

func TestToastShowsAndTimesOut(t *testing.T) {
	tt := ui.NewTester(func() {
		myarc.Button("Save", myarc.ButtonProps{OnClick: func() {
			feedback.Toast("Saved", feedback.ToastProps{Duration: 1500 * time.Millisecond})
		}})
	}, 360, 240)
	t.Cleanup(tt.Close)

	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Saved") {
		t.Fatalf("toast not shown among %q", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if tt.HasText("Saved") {
		t.Error("toast did not time out")
	}
	checkUntracked(t, tt)
}

func TestToastStackQueueCountsAndActions(t *testing.T) {
	queue := feedback.NewToastQueue(4)
	undone := false
	tt := ui.NewTester(func() {
		feedback.ToastStack(queue, feedback.ToastStackProps{})
		myarc.Button("Push", myarc.ButtonProps{OnClick: func() {
			queue.Put(feedback.StackToast{Title: "Archived", Action: "Undo", OnAction: func() { undone = true }})
			queue.Put(feedback.StackToast{Title: "Synced", Duration: -1})
		}})
	}, 420, 320)
	t.Cleanup(tt.Close)

	if err := tt.Click("Push"); err != nil {
		t.Fatal(err)
	}
	if got := queue.Count.Peek(); got != 2 {
		t.Fatalf("count = %d, want 2", got)
	}
	if !tt.HasText("Archived") || !tt.HasText("Synced") {
		t.Fatalf("stack texts = %q", tt.Texts())
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	if !undone {
		t.Error("toast action did not run")
	}
	if got := queue.Count.Peek(); got != 1 {
		t.Fatalf("count after action = %d, want 1", got)
	}
	if err := tt.Click("Dismiss notification"); err != nil {
		t.Fatal(err)
	}
	if got := queue.Count.Peek(); got != 0 {
		t.Fatalf("count after dismiss = %d, want 0", got)
	}
	checkUntracked(t, tt)
}

func TestUsageMeterFollowsSegments(t *testing.T) {
	segments := ui.NewSignalFunc([]feedback.UsageSegment{
		{ID: "files", Label: "Files", Value: 4},
		{ID: "media", Label: "Media", Value: 5},
	}, nil)
	tt := ui.NewTester(func() {
		feedback.UsageMeter(feedback.UsageMeterProps{
			Label: "Workspace storage", Limit: func() float64 { return 10 },
			Segments: segments.Get, Unit: "GB",
		})
	}, 420, 320)
	t.Cleanup(tt.Close)

	if !tt.HasText("Workspace storage") || !tt.HasText("Near limit") {
		t.Fatalf("meter texts = %q", tt.Texts())
	}
	segments.Set([]feedback.UsageSegment{{ID: "files", Label: "Files", Value: 12}})
	tt.Frame()
	if !tt.HasText("Over limit") {
		t.Errorf("meter did not report over limit: %q", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestStepperNavigatesCompletedSteps(t *testing.T) {
	current := ui.NewSignal(2)
	chosen := -1
	tt := ui.NewTester(func() {
		feedback.Stepper(feedback.StepperProps{
			Steps:   []feedback.StepDef{{Label: "Cart"}, {Label: "Shipping"}, {Label: "Payment"}},
			Current: current,
			OnStepSelect: func(i int) {
				chosen = i
				current.Set(i)
			},
		})
	}, 460, 240)
	t.Cleanup(tt.Close)

	if err := tt.Click("Cart"); err != nil {
		t.Fatal(err)
	}
	if chosen != 0 || current.Peek() != 0 {
		t.Fatalf("step = %d, current = %d; want 0", chosen, current.Peek())
	}
	current.Set(3)
	tt.Frame()
	if !tt.HasText("All steps complete") {
		t.Errorf("completion not shown among %q", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestCountdownReachesLiveState(t *testing.T) {
	complete := false
	tt := ui.NewTester(func() {
		feedback.Countdown(feedback.CountdownProps{
			Target:     time.Now().Add(2 * time.Second),
			Label:      "Launch in",
			OnComplete: func() { complete = true },
		})
	}, 420, 240)
	t.Cleanup(tt.Close)

	if !tt.HasText("02") {
		t.Fatalf("countdown texts = %q", tt.Texts())
	}
	tt.Advance(3 * time.Second)
	if !complete || !tt.HasText("Live now") {
		t.Errorf("complete = %v, texts = %q", complete, tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestOnboardingChecklistCompletesSteps(t *testing.T) {
	completed := ui.NewSignalFunc[[]string](nil, nil)
	tt := ui.NewTester(func() {
		feedback.OnboardingChecklist(feedback.OnboardingChecklistProps{
			Title:     "Set up your workspace",
			Completed: completed,
			Steps: []feedback.OnboardingStep{
				{ID: "invite", Title: "Invite your team"},
				{ID: "connect", Title: "Connect GitHub", ActionLabel: "Connect", OnAction: func() error { return nil }},
			},
		})
	}, 460, 360)
	t.Cleanup(tt.Close)

	if err := tt.Click("Invite your team"); err != nil {
		t.Fatal(err)
	}
	if got := len(completed.Peek()); got != 1 {
		t.Fatalf("completed = %v, want one step", completed.Peek())
	}
	if err := tt.Click("Details for Connect GitHub"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Connect"); err != nil {
		t.Fatal(err)
	}
	if got := len(completed.Peek()); got != 2 {
		t.Fatalf("completed = %v, want both steps", completed.Peek())
	}
	if !tt.HasText("You’re all set") {
		t.Errorf("done title missing from %q", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestCookieConsentRejectsAndReopensPreferences(t *testing.T) {
	value := ui.NewSignalFunc[map[string]bool](nil, nil)
	tt := ui.NewTester(func() {
		feedback.CookieConsent(feedback.CookieConsentProps{Value: value})
	}, 480, 400)
	t.Cleanup(tt.Close)

	if err := tt.Click("Reject all"); err != nil {
		t.Fatal(err)
	}
	choice := value.Peek()
	if !choice["necessary"] || choice["analytics"] {
		t.Fatalf("choice = %v, want only required cookies", choice)
	}
	if !tt.HasText("Cookie settings") {
		t.Errorf("reopen button missing from %q", tt.Texts())
	}
	if err := tt.Click("Cookie settings"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Cookie preferences") {
		t.Errorf("preferences missing from %q", tt.Texts())
	}
	checkUntracked(t, tt)
}

func TestAnnouncementBarRotatesAndDismisses(t *testing.T) {
	tt := ui.NewTester(func() {
		feedback.AnnouncementBar(feedback.AnnouncementBarProps{
			Messages: []feedback.Announcement{
				{ID: "sale", Message: "Fall sale: 30 percent off."},
				{ID: "launch", Message: "Workflows are now in beta."},
			},
			Interval:    100 * time.Millisecond,
			Dismissible: true,
		})
	}, 520, 200)
	t.Cleanup(tt.Close)

	if !tt.HasText("Fall sale: 30 percent off.") {
		t.Fatalf("bar texts = %q", tt.Texts())
	}
	tt.Advance(150 * time.Millisecond)
	if !tt.HasText("Workflows are now in beta.") {
		t.Errorf("bar did not rotate: %q", tt.Texts())
	}
	if err := tt.Click("Dismiss announcement"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if tt.HasText("Workflows are now in beta.") {
		t.Errorf("bar did not dismiss: %q", tt.Texts())
	}
	checkUntracked(t, tt)
}
