package core

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/irfan/orion/internal/model"
	"github.com/irfan/orion/internal/skills"
)

func TestProviderRouting(t *testing.T) {
	t.Run("no lexical steering or tool execution on direct answers", func(t *testing.T) {
		a := deferralTestAgent(t)
		legacy := capabilityCost(a.toolDefinitions())
		a.cfg.ProviderRouting = true
		cold, n := a.toolDefinitionsWithStable()
		t.Logf("fixture schema CT legacy=%d provider=%d stable=%d", legacy, capabilityCost(cold), n)
		if n != len(cold) || !defNameSet(cold)["tool_search"] || !defNameSet(cold)["web_search"] || capabilityCost(cold) > coldCapabilityLimit || capabilityCost(cold) >= legacy {
			t.Fatal("cold prefix contract")
		}
		if strings.Contains(a.SystemPrompt(), legacyDiscovery) {
			t.Fatal("two discovery policies")
		}
		for _, input := range []string{"হাই", "বাংলা গান চালাও", "gan chalao na", "আজ সিঙ্গাপুরে বৃষ্টি হবে?", "Do not open Firefox", "স্ক্রিনশট নাও", "open Downloads", "brightness barai dao", "dark mode on koro", "নাইট লাইট বন্ধ করো", "turn on bluetooth", "ওয়াইফাই বন্ধ করো", "কিছু click করবে না"} {
			a := deferralTestAgent(t)
			a.cfg.ProviderRouting = true
			a.RestoreRevealedTools([]string{"input"})
			p := &fakeProvider{chatFn: func(call int, req model.ChatRequest) (*model.ChatResponse, error) {
				if call != 1 || !reflect.DeepEqual(cold, req.Tools) || len(a.RevealedTools()) != 0 {
					t.Fatalf("changed first step for %q", input)
				}
				for _, m := range req.Messages {
					if m.Role == "system" && (strings.Contains(m.Content, darkFirstActionSteer900) || strings.Contains(m.Content, netToggleFirstActionSteer899)) {
						t.Fatalf("legacy toggle steering crossed provider routing boundary for %q", input)
					}
				}
				return textResponse("ok"), nil
			}}
			a.provider = p
			out, err := a.Run(context.Background(), input)
			if err != nil || out != "ok" || p.chatCalls != 1 {
				t.Fatalf("%q: %q, %v, calls=%d", input, out, err, p.chatCalls)
			}
		}
	})
	t.Run("provider request then native call", func(t *testing.T) {
		a := deferralTestAgent(t)
		a.cfg.ProviderRouting = true
		prefix, n := a.toolDefinitionsWithStable()
		p := &fakeProvider{chatFn: func(call int, req model.ChatRequest) (*model.ChatResponse, error) {
			switch call {
			case 1:
				return toolCallResponse("a", "tool_search", `{"query":"datetime"}`), nil
			case 2:
				if len(req.Tools) <= n || !reflect.DeepEqual(req.Tools[:n], prefix) || !defNameSet(req.Tools)["datetime"] {
					t.Fatal("native schema missing or prefix changed")
				}
				return toolCallResponse("b", "datetime", "{}"), nil
			default:
				m := req.Messages[len(req.Messages)-1]
				if m.Role != "tool" || strings.Contains(m.Content, "Error") || strings.Contains(m.Content, "unavailable") || m.Content == "" {
					t.Fatalf("missing datetime result (role %q)", m.Role)
				}
				return textResponse("ok"), nil
			}
		}}
		a.provider = p
		out, err := a.Run(context.Background(), "বাংলা গান চালিও না, সময় বলো")
		if err != nil || out != "ok" || p.chatCalls != 3 {
			t.Fatalf("out=%q err=%v calls=%d", out, err, p.chatCalls)
		}
	})
	t.Run("bounded reveal and skill scope", func(t *testing.T) {
		a := deferralTestAgent(t)
		a.cfg.ProviderRouting = true
		ctx := context.Background()
		frozen := withOfferedTools(ctx, a.toolDefinitions())
		for _, args := range []string{`{"query":"take a screenshot"}`, `{"query":"tool_search"}`, `{"query":"input","other":true}`, `{}`} {
			if res, denied := a.executeToolResult(ctx, model.ToolCall{Name: "tool_search", Arguments: args}); !res.Failed || denied {
				t.Errorf("accepted %s", args)
			}
		}
		if len(a.RevealedTools()) != 0 {
			t.Fatal("invalid request changed visibility")
		}
		for _, name := range []string{"datetime", "screenshot", "file_write", "input", "ground", "grep", "shell_exec", "cron_list"} {
			if tool, ok := a.tools.Get(name); ok {
				t.Logf("%s CT %d", name, capabilityCost([]model.ToolDefinition{tool.Definition()}))
			}
			args, _ := json.Marshal(map[string]string{"query": name})
			if res, denied := a.executeToolResult(ctx, model.ToolCall{Name: "tool_search", Arguments: string(args)}); res.Failed || denied {
				t.Errorf("cannot prepare %s: %s", name, res.Text)
				continue
			}
			defs := a.toolDefinitions()
			if !defNameSet(defs)[name] || capabilityCost(defs) > capabilityLimit {
				t.Fatalf("bad schema set after %s", name)
			}
		}
		prepared := a.prepareToolCall(frozen, model.ToolCall{Name: "datetime", Arguments: "{}"})
		if !prepared.done || !prepared.failed {
			t.Fatal("same response called unoffered tool")
		}
		a.setActiveSkill(skills.Skill{Name: "web-only", Tools: []string{"web_search"}})
		got := defNameSet(a.toolDefinitions())
		if !got["web_search"] || !got["skill"] || len(got) != 2 {
			t.Fatal("skill restriction or exit lost")
		}
		if _, failed := a.prepareCapability(json.RawMessage(`{"query":"input"}`)); !failed {
			t.Fatal("out-of-scope reveal")
		}
	})
}

// The prior provider's reported prompt is not the next request: old
// screenshots may have been evicted and schemas may have changed. The
// model-led path must decide at the physical call boundary, not from
// the old projection, while still refusing a truly unaffordable call.
func TestProviderRoutingProjectsActualNextRequest(t *testing.T) {
	for _, tc := range []struct {
		name           string
		ceiling, calls int
	}{
		{"affordable changed request", 30000, 2},
		{"unaffordable next request", 18001, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := deferralTestAgent(t)
			a.cfg.ProviderRouting = true
			a.cfg.PerTurnTokenCeiling = tc.ceiling
			p := &fakeProvider{chatFn: func(call int, req model.ChatRequest) (*model.ChatResponse, error) {
				if call == 1 {
					r := toolCallResponse("search", "tool_search", `{"query":"datetime"}`)
					r.Usage = model.Usage{PromptTokens: 18000, TotalTokens: 18000}
					return r, nil
				}
				if !defNameSet(req.Tools)["datetime"] {
					t.Fatal("reveal missing from the next request")
				}
				if got := estimateTurnPlan(req.Messages, req.Tools, 0, 0).EstPromptTokens; got >= 12000 {
					t.Fatalf("fixture should be affordable: estimate %d", got)
				}
				return textResponse("complete"), nil
			}}
			a.provider = p
			out, err := a.Run(context.Background(), "Find the current time")
			if p.chatCalls != tc.calls {
				t.Fatalf("provider calls %d, want %d; reply %q error %v", p.chatCalls, tc.calls, out, err)
			}
			if tc.calls == 2 && (err != nil || out != "complete") {
				t.Fatalf("affordable request blocked: %q %v", out, err)
			}
			if tc.calls == 1 {
				var stop *TurnCeilingError
				if !errors.As(err, &stop) {
					t.Fatalf("want ceiling stop, got %v", err)
				}
			}
		})
	}
}
