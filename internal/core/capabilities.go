package core

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/irfan/orion/internal/model"
	"github.com/irfan/orion/internal/permissions"
	"github.com/irfan/orion/internal/tools"
)

// Count the OpenAI-shaped wire, including wrappers. This is a planning
// estimate. Actual provider usage (even on retries) owns the ledger.
const capabilityLimit = 2300
const coldCapabilityLimit = 700

func capabilityCost(defs []model.ToolDefinition) int {
	type entry struct {
		Type     string               `json:"type"`
		Function model.ToolDefinition `json:"function"`
	}
	wire := make([]entry, 0, len(defs))
	for _, d := range defs {
		wire = append(wire, entry{"function", d})
	}
	b, err := json.Marshal(wire)
	if err != nil {
		return capabilityLimit + 1
	}
	return model.CountTokens(string(b))
}

var capabilityID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

const providerDiscovery = "Answer conversation directly. Choose tools from their schemas. For fresh facts use a current source. For a hidden action request its exact ID with tool_search, then use its schema. Prepare at most one new ID per step. Stop on an unavailable capability. Never claim a completed action without matching evidence. "

func capabilityMenu(names []string) model.ToolDefinition {
	return model.ToolDefinition{Name: "tool_search", Description: "Prepare one named tool for a later step without running it. Use an already visible tool directly. Available IDs: " + strings.Join(names, " "), Parameters: map[string]any{
		"type": "object", "properties": map[string]any{"query": map[string]any{"type": "string"}}, "required": []string{"query"}, "additionalProperties": false,
	}}
}

// Compile only from the registered tools, active skill and task-local
// reveals. Neither the user message nor a free-form purpose is an input.
// Names are bounded and checked before entering the trusted menu.
func (a *Agent) capabilityDefinitions(recent []string) ([]model.ToolDefinition, int) {
	var defs []model.ToolDefinition
	allowed := func(name string) bool {
		if !capabilityID.MatchString(name) {
			return false
		}
		_, exists := a.tools.Get(name)
		ok, _ := a.skillAllows(name)
		return exists && ok
	}
	menu := allowed("tool_search")
	var names []string
	for _, tool := range a.tools.List() {
		name := tool.Name()
		if name != "tool_search" && allowed(name) {
			names = append(names, name)
		}
	}
	if menu {
		// Keep the cold prefix bounded even with many dynamic extensions.
		// Overflow tools can still be requested by their exact registered ID.
		n := len(names)
		if n > 128 {
			n = 128
		}
		for n > 0 && capabilityCost([]model.ToolDefinition{capabilityMenu(names[:n])}) > 400 {
			n = n * 3 / 4
		}
		defs = append(defs, capabilityMenu(names[:n]))
	}
	seen := map[string]bool{"tool_search": true}
	add := func(name string, limit int) {
		if !allowed(name) {
			return
		}
		tool, _ := a.tools.Get(name)
		key := permissions.NormalizeToolName(name)
		if seen[key] {
			return
		}
		d := tool.Definition()
		if d.Name != tool.Name() {
			return
		}
		candidate := append(defs, d)
		if capabilityCost(candidate) <= limit {
			defs = candidate
			seen[key] = true
		}
	}
	if menu {
		for _, name := range []string{"web_search", "calculator", "web_fetch"} {
			add(name, coldCapabilityLimit)
		}
	} else {
		// Restricted skills may forbid discovery. Keep skill exit and
		// offer allowed native schemas directly within the same total cap.
		add("skill", capabilityLimit)
		for _, name := range names {
			add(name, capabilityLimit)
		}
		return defs, len(defs)
	}
	// For a large requested schema drop optional cold definitions
	// from the end. Preserve the menu and the complete requested tool.
	if len(recent) > 0 {
		name := recent[len(recent)-1]
		if tool, ok := a.tools.Get(name); ok && allowed(name) && !seen[permissions.NormalizeToolName(name)] {
			requested := tool.Definition()
			for len(defs) > 1 && capabilityCost(append(defs, requested)) > capabilityLimit {
				delete(seen, permissions.NormalizeToolName(defs[len(defs)-1].Name))
				defs = defs[:len(defs)-1]
			}
		}
	}
	stable := len(defs)
	for i := len(recent) - 1; i >= 0; i-- {
		add(recent[i], capabilityLimit)
	}
	return defs, stable
}

// A malformed/restricted/oversized request must never acknowledge a
// reveal that won't fit. Do not pass phrases to the legacy fuzzy search.
func (a *Agent) prepareCapability(args json.RawMessage) (tools.ToolResult, bool) {
	var fields map[string]json.RawMessage
	var name string
	if json.Unmarshal(args, &fields) != nil || len(fields) != 1 || json.Unmarshal(fields["query"], &name) != nil || !capabilityID.MatchString(name) || name == "tool_search" {
		return tools.TextOnly("invalid_args: request one exact tool ID"), true
	}
	tool, ok := a.tools.Get(name)
	if !ok || tool.Name() != name {
		return tools.TextOnly("unavailable: use an exact registered ID"), true
	}
	if ok, _ := a.skillAllows(name); !ok {
		return tools.TextOnly("denied: capability outside skill scope"), true
	}
	defs, _ := a.capabilityDefinitions([]string{name})
	for _, d := range defs {
		if d.Name == name {
			a.revealTools([]string{name})
			return tools.TextOnly(tools.ToolSearchRevealedPrefix + " " + name + "\nUse the definition directly on the next step."), false
		}
	}
	return tools.TextOnly("unavailable: schema exceeds the tool budget"), true
}

type offeredToolsKey struct{}

// Freeze this step's schema set. A reveal in an earlier wave of the
// same provider response cannot authorize a surprise sibling action.
func withOfferedTools(ctx context.Context, defs []model.ToolDefinition) context.Context {
	ids := make(map[string]bool, len(defs))
	for _, d := range defs {
		ids[permissions.NormalizeToolName(d.Name)] = true
	}
	return context.WithValue(ctx, offeredToolsKey{}, ids)
}
