package core

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/irfan/orion/internal/model"
)

// 13,329 side + 1,000 child + 6,685 main leaves insufficient
// room for the next prompt. It must not reach the provider.
func TestSimpleBrowserBudgetIncludesSideChannel418(t *testing.T) {
	tool := &browserStubTool289{}
	var a *Agent
	prov := &fakeProvider{chatFn: func(call int, req model.ChatRequest) (*model.ChatResponse, error) {
		if call == 1 {
			// Delegated work consumed mid-turn (pre-turn
			// subagent usage is reset at turn start, unlike
			// the side leg which folds in by design).
			a.AddSubagentUsage(1000)
		}
		if call >= 3 {
			// Reserve-final legitimately strips tools here
			// (main 14,370 + 2x6,685 >= 25,000); the title
			// answer is delivered from gathered evidence.
			r := textResponse("page title read")
			r.Usage = model.Usage{PromptTokens: 6685, TotalTokens: 6685}
			return r, nil
		}
		if len(req.Tools) == 0 {
			r := textResponse("forced final without evidence")
			r.Usage = model.Usage{PromptTokens: 6685, TotalTokens: 6685}
			return r, nil
		}
		return simpleBrowserStep314(fmt.Sprintf("nav-%d", call), "navigate", call, 6685), nil
	}}
	a, _, _ = budgetTestAgent(t, prov, tool)
	a.RestoreRevealedTools([]string{"browser"})
	a.AddSideChannelUsage(model.Usage{PromptTokens: 13329, TotalTokens: 13329})
	var ev ProgressEvent
	seen := false
	out, err := a.RunWithEventHandler(context.Background(), "open the page and tell me the title", func(e ProgressEvent) {
		if e.Kind == EventTurnFinished {
			ev, seen = e, true
		}
	})
	var ceiling *TurnCeilingError
	if !errors.As(err, &ceiling) || out != "" || ceiling.Used != 21014 {
		t.Fatalf("want projected budget stop after 21014, got %q %v", out, err)
	}
	if prov.calls() != 1 || tool.calls.Load() != 1 {
		t.Fatalf("unexpected extra work %d/%d", prov.calls(), tool.calls.Load())
	}
	if !seen {
		t.Fatal("no TurnFinished event")
	}
	if ev.SideTokens != 13329 {
		t.Errorf("SideTokens = %d, want 13329 (side breakout stays honest)", ev.SideTokens)
	}
	if ev.Usage.TotalTokens != 21014 {
		t.Fatalf("usage = %d, want 21014", ev.Usage.TotalTokens)
	}
}

// The budget itself is not removed: main-loop spend alone at/over
// 25,000 still stops before further provider spend, and the
// reported Used includes the side leg exactly once.
func TestSimpleBrowserBudgetStillStopsOnMainSpend418(t *testing.T) {
	tool := &browserStubTool289{}
	prov := &fakeProvider{chatFn: func(call int, req model.ChatRequest) (*model.ChatResponse, error) {
		return simpleBrowserStep314("big-1", "navigate", call, 26000), nil
	}}
	a, _, _ := budgetTestAgent(t, prov, tool)
	a.RestoreRevealedTools([]string{"browser"})
	a.AddSideChannelUsage(model.Usage{PromptTokens: 13329, TotalTokens: 13329})
	_, err := a.Run(context.Background(), "open the huge page and tell me the title")
	var cerr *TurnCeilingError
	if !errors.As(err, &cerr) {
		t.Fatalf("err = %v, want TurnCeilingError", err)
	}
	if cerr.Ceiling != 25000 || cerr.Used != 39329 {
		t.Errorf("ceiling/used = %d/%d, want 25000/39329 (main + side)", cerr.Ceiling, cerr.Used)
	}
	if prov.calls() != 1 || tool.calls.Load() != 1 {
		t.Errorf("calls/executions = %d/%d, want 1/1 (no further spend)", prov.calls(), tool.calls.Load())
	}
}
