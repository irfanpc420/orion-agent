package model

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPoolOutcomeAndPreferredFreeModel(t *testing.T) {
	native := []ToolDefinition{{Name: "lookup", Parameters: map[string]any{"required": []string{"city"}}}}
	if validPoolCalls(native, []ToolCall{{Name: "lookup", Arguments: "{}"}}) ||
		!validPoolCalls(native, []ToolCall{{Name: "lookup", Arguments: `{"city":"Dhaka"}`}}) {
		t.Fatal("required fields in native tool definitions must be checked")
	}
	const a, b = "vendor/a:free", "vendor/b:free"
	fake := &fakeFreePool{catalog: catalogJSON(freeModel(a), freeModel(b))}
	server := httptest.NewServer(fake.handler())
	defer server.Close()
	p := newPoolProvider(t, server, FreePoolConfig{})
	req := toolReq()
	req.PreferredFreeModel = b
	resp, err := p.Chat(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.PoolModelID != b {
		t.Fatal("preference lost")
	}
	st := p.state.stats[b]
	if st.ToolSuccesses != 0 || st.ToolCallResponses != 0 || st.Successes != 1 {
		t.Fatalf("text response misclassified: %+v", st)
	}
	p.recordSuccess(b, true, validPoolCalls(req.Tools, []ToolCall{{Name: "noop", Arguments: "{}"}}), time.Second)
	p.recordSuccess(b, true, validPoolCalls(req.Tools, []ToolCall{{Name: "bad", Arguments: "{}"}}), time.Second)
	p.recordSuccess(b, true, validPoolCalls(req.Tools, []ToolCall{{Name: "noop", Arguments: "[]"}}), time.Second)
	if st.ToolAttempts != 4 || st.ToolSuccesses != 1 {
		t.Fatal("invalid tool response credited")
	}
	streamed, err := p.Stream(context.Background(), req, func(string) error { return nil })
	if err != nil || streamed.PoolModelID != b {
		t.Fatalf("stream preference: %+v %v", streamed, err)
	}
	bad := &ChatResponse{Message: Message{Role: "assistant", ToolCalls: []ToolCall{{Name: "unlisted", Arguments: "{}"}}}}
	p.acceptResponse(b, req, bad, time.Millisecond)
	if bad.PoolModelID != "" {
		t.Fatal("invalid tool call seeded a preference")
	}
	p.state.mu.Lock()
	st.CooldownUntil = time.Now().Add(time.Hour)
	p.state.mu.Unlock()
	for _, id := range []string{b, "vendor/paid"} {
		req.PreferredFreeModel = id
		r, err := p.Chat(context.Background(), req)
		if err != nil || r.PoolModelID != a {
			t.Fatal("ineligible preference used", err)
		}
	}
}

func TestPartialPromptCoverage(t *testing.T) {
	known := Usage{PromptTokens: 1000, PromptCacheHitTokens: 800, CacheReported: true, CacheCoveredPromptTokens: 1000}
	unknown := Usage{PromptTokens: 9000}
	for _, order := range [][]Usage{{known, unknown}, {unknown, known}} {
		var u Usage
		for _, part := range order {
			u.Add(part)
		}
		if u.CoveredPrompt() != 1000 || u.CacheHit() != 800 || u.CacheMiss() != 9200 {
			t.Fatalf("mixed usage %+v", u)
		}
		var total Usage
		total.Add(u)
		total.Add(Usage{PromptTokens: 500, CacheReported: true, CacheCoveredPromptTokens: 500})
		if total.CoveredPrompt() != 1500 || total.PromptTokens-total.CoveredPrompt() != 9000 {
			t.Fatal("lost zero or unknown")
		}
	}
}
