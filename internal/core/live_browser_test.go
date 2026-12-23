package core

import (
	"context"
	"github.com/irfan/orion/internal/model"
	"testing"
)

func TestLiveRoutingAndDiscovery(t *testing.T) {
	var requests []model.ChatRequest
	p := &fakeProvider{chatFn: func(n int, req model.ChatRequest) (*model.ChatResponse, error) {
		requests = append(requests, req)
		if n == 1 {
			res := toolCallResponse("x", "mcp__live__status", "{}")
			res.PoolModelID = "vendor/a:free"
			return res, nil
		}
		return textResponse("done"), nil
	}}
	a := deferralTestAgentWithProvider(t, p)
	for _, op := range liveActions {
		if err := a.tools.Register(&gateStubTool{name: "mcp__live__" + op}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := a.Run(context.Background(), "লাইভ ব্রাউজিং করো"); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 2 {
		t.Fatalf("got %d model calls", len(requests))
	}
	for _, req := range requests {
		if len(req.Tools) != 12 || req.StableTools != 12 {
			t.Fatalf("missing stable workflow %v", defNameSet(req.Tools))
		}
		for i, d := range req.Tools {
			if d.Name != "mcp__live__"+liveActions[i] {
				t.Fatal(d.Name)
			}
		}
	}
	if requests[1].PreferredFreeModel != "vendor/a:free" {
		t.Fatal("lost free model hint")
	}
	if _, err := a.Run(context.Background(), "Calculate the sum of 2 and 4"); err != nil {
		t.Fatal(err)
	}
	if last := requests[len(requests)-1]; last.PreferredFreeModel != "" || !defNameSet(last.Tools)["calculator"] {
		t.Fatal("live workflow leaked across tasks")
	}
	hits := a.tools.SearchDeferred("ক্লিক", 5)
	if len(hits) == 0 || hits[0].Name() != "mcp__live__click" {
		t.Fatal("Bengali click lookup failed")
	}
	if len(a.tools.SearchDeferred("ব্রাউজিং", 5)) == 0 {
		t.Fatal("Bengali browser lookup failed")
	}
	denied := a.prepareToolCall(lockLiveRoute(context.Background()), model.ToolCall{Name: " BROWSER ", Arguments: "{}"})
	if !denied.failed || !denied.done {
		t.Fatal("wrong browser dispatch allowed")
	}
}
