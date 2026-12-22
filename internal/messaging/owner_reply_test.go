package messaging

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/irfan/orion/internal/core"
	"github.com/irfan/orion/internal/model"
)

func TestOwnerReply(t *testing.T) {
	t.Run("cost only", func(t *testing.T) {
		s := &core.TurnStats{Tokens: 12000, SubagentTokens: 3000, CacheHitTokens: 6000, CacheReported: true, Provider: "custom", Model: "route", ServingModels: []string{"model"}}
		if got := OwnerFooter(s); got != "— 12,000 tokens · 6,000 cached" {
			t.Fatalf("footer %q", got)
		}
		s.UsageUnknown = true
		if got := OwnerFooter(s); got != "— tokens UNKNOWN" {
			t.Fatalf("partial receipt %q", got)
		}
		s.UsageUnknown = false
		s.UsageSource = model.UsageSourceEstimated
		s.CacheReported = false
		if got := OwnerFooter(s); got != "— 12,000 tokens (est.)" {
			t.Fatalf("estimated %q", got)
		}
	})
	t.Run("literal content preserved", func(t *testing.T) {
		raw := "🙂 **ঢাকা:** <a> & `**x**`\n```\n**raw**\n```\n**open"
		text, spans := finalEntities(raw)
		if text != strings.Replace(raw, "**ঢাকা:**", "ঢাকা:", 1) || len(spans) != 1 || spans[0] != (finalEntity{"bold", 3, 5}) {
			t.Fatalf("text %q, entities %+v", text, spans)
		}
	})
	t.Run("fresh and edit use native entities", func(t *testing.T) {
		fake := &streamFake{}
		server := httptest.NewServer(fake)
		defer server.Close()
		g := newTestGateway(t, server)
		ctx := context.Background()
		for _, id := range []int64{0, 23} {
			if err := g.deliverAnswer(ctx, 81, id, "🙂 **ঢাকা:** <b> &"); err != nil {
				t.Fatal(err)
			}
		}
		sent, edits, _ := fake.snapshot()
		if len(sent) != 1 || len(edits) != 1 || edits[0].MessageID != 23 || sent[0].Text != "🙂 ঢাকা: <b> &" || sent[0].Text != edits[0].Text || sent[0].ParseMode != "" || edits[0].ParseMode != "" || len(sent[0].Entities) != 1 || len(edits[0].Entities) != 1 || edits[0].Entities[0] != (finalEntity{"bold", 3, 5}) {
			t.Fatal("missing bold entity or changed owner message")
		}
	})
	t.Run("UTF16 chunk boundary", func(t *testing.T) {
		fake := &streamFake{}
		srv := httptest.NewServer(fake)
		defer srv.Close()
		g := newTestGateway(t, srv)
		if err := g.deliverAnswer(context.Background(), 81, 87, "**"+strings.Repeat("🙂", MaxMessageLength/2+1)+"**"); err != nil {
			t.Fatal(err)
		}
		sent, edits, _ := fake.snapshot()
		if len(sent) != 1 || len(edits) != 1 || len(sent[0].Entities) != 1 || len(edits[0].Entities) != 1 || sent[0].Entities[0] != (finalEntity{"bold", 0, 2}) || edits[0].Entities[0].Length != MaxMessageLength {
			t.Fatal("split entity not clipped to UTF-16 chunk")
		}
	})
}
