package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/yldm-ai/dr-terminal/apps/terminal/internal/snippets"
	"github.com/yldm-ai/dr-terminal/apps/terminal/internal/state"
	"github.com/yldm-ai/dr-terminal/pkg/protocol"
)

// A rebuilt list hands its views, the keyboard focus among them, on to the
// views with the same TestID. These tests press Enter twice on a button that
// takes its item out of the list: the second press must not reach the next item.

func TestSecondEnterKeepsNextSnippet(t *testing.T) {
	for _, tc := range []struct {
		name  string
		idiom core.Idiom
		size  core.Size
	}{
		{"desktop", core.IdiomDesktop, core.Size{Width: 1280, Height: 800}},
		{"phone", core.IdiomPhone, core.Size{Width: 390, Height: 844}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var store *state.Store
			a := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				store = state.NewStore(cx, state.Options{DemoMode: true})
				return snippets.View{Store: store}
			}, nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: tc.idiom}), nsgotest.Size(tc.size.Width, tc.size.Height), nsgotest.Locale("en-US"))

			before := store.Snippets.Get()
			a.Focus("id:snippet-delete-" + before[1].ID)
			a.Key("enter")
			a.Key("enter")

			after := store.Snippets.Get()
			if len(after) != len(before)-1 {
				t.Fatalf("snippets after two presses of Enter = %d, want %d", len(after), len(before)-1)
			}
			if after[0].ID != before[0].ID || after[1].ID != before[2].ID {
				t.Fatalf("wrong snippet deleted, left %v", after)
			}
		})
	}
}

// startTwoPrompts opens two panes that both wait for an approval and returns
// them in the activity list's order.
func startTwoPrompts(t *testing.T) (a *nsgotest.App, store *state.Store, top, next string) {
	t.Helper()
	a, store = startDesktopTestApp(t, nsgotest.Environment(core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}))
	first := store.ActiveBlock().BlockID
	scopeRun(a, store, func() {
		store.Dispatch("pane.split", map[string]any{"direction": "right"})
	})
	second := store.ActiveBlock().BlockID
	a.Advance(300 * time.Millisecond)
	scopeRun(a, store, func() {
		for _, id := range []string{first, second} {
			store.Blocks[id].Terminal.Feed([]byte("Claude Code v2.1\r\nDo you want to proceed? (y/n)\r\n"))
		}
	})
	a.WaitUntil(2*time.Second, func() bool { return promptWaits(store, first) && promptWaits(store, second) })
	scopeRun(a, store, func() {
		store.ActivitySort.Set(state.ActivityByPriority)
		store.SidebarOpen.Set(true)
		store.SidebarTab.Set(state.SidebarActivity)
	})
	items := store.ActiveItems()
	return a, store, items[0].Block.BlockID, items[1].Block.BlockID
}

func promptWaits(store *state.Store, id string) bool {
	return store.Blocks[id].Status.State == protocol.ProgramStateBlocked
}

func TestSecondEnterKeepsNextApproval(t *testing.T) {
	for _, action := range []string{"approve", "deny"} {
		t.Run(action, func(t *testing.T) {
			a, store, top, next := startTwoPrompts(t)
			a.Focus("id:activity-" + action + "-" + top)
			a.Key("enter")
			a.WaitUntil(2*time.Second, func() bool { return !promptWaits(store, top) })
			a.Key("enter")
			if !promptWaits(store, next) {
				t.Fatal("the second Enter answered the next pane's prompt")
			}
		})
	}
}

// The prompt under the focused button may also be answered elsewhere, in the
// pane itself or by another client.
func TestEnterKeepsNextApprovalOncePromptIsAnsweredElsewhere(t *testing.T) {
	for _, action := range []string{"approve", "deny"} {
		t.Run(action, func(t *testing.T) {
			a, store, top, next := startTwoPrompts(t)
			a.Focus("id:activity-" + action + "-" + top)
			scopeRun(a, store, func() {
				store.UpdateBlockStatus(top, protocol.ProgramStatus{State: protocol.ProgramStateWorking})
			})
			a.Key("enter")
			if !promptWaits(store, next) {
				t.Fatal("Enter answered the next pane's prompt")
			}
		})
	}
}
