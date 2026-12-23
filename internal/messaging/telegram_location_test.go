package messaging

// Location consent on Telegram (owner order 2026-12-15): a shared
// location message is stored per (chat, sender) with expiry and acked —
// never a turn, never coordinates in the ack/history — and the
// next turn carries the consented origin in ctx plus a
// coordinate-free note so the model uses origin:"shared".
// /location sends the native request-location keyboard, accepts a
// manual place, reports status and clears.

import (
	"context"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irfan/orion/internal/core"
	"github.com/irfan/orion/internal/model"
	"github.com/irfan/orion/internal/origin"
)

func TestSendLocationRequestKeyboard(t *testing.T) {
	fake := &streamFake{}
	srv := httptest.NewServer(fake)
	defer srv.Close()
	g := newTestGateway(t, srv)
	if err := g.SendLocationRequest(context.Background(), 77); err != nil {
		t.Fatalf("SendLocationRequest: %v", err)
	}
	kbs := fake.keyboardsSnapshot()
	if len(kbs) != 1 {
		t.Fatalf("sent %d keyboard messages, want 1", len(kbs))
	}
	for _, want := range []string{`"request_location":true`, `"one_time_keyboard":true`, "30"} {
		if !strings.Contains(kbs[0], want) {
			t.Errorf("location request body missing %q: %s", want, kbs[0])
		}
	}
	sent, _, _ := fake.snapshot()
	if len(sent) != 1 || !strings.Contains(sent[0].Text, "/location") {
		t.Errorf("location request text = %+v, want decline/manual alternative named", sent)
	}
}

func TestLocationShareStoredAckedAndInjectedNextTurn(t *testing.T) {
	store := origin.NewStore(nil)
	loc := mediaUpdate(1, 77, 77, "location")
	textUpd := Update{UpdateID: 2, Message: &TGMessage{
		MessageID: 2, Chat: TGChat{ID: 77}, From: &TGUser{ID: 77},
		Text: "কাছে মসজিদ কোথায়?",
	}}
	fake := &streamFake{updates: []Update{loc, textUpd}}
	srv := httptest.NewServer(fake)
	defer srv.Close()
	g, err := NewTelegramGateway(testToken, WithBaseURL(srv.URL), WithAllowAll(time.Hour), WithOriginStore(store))
	if err != nil {
		t.Fatalf("NewTelegramGateway: %v", err)
	}
	var mu sync.Mutex
	var gotText string
	var gotOrigin origin.Origin
	var gotOK bool
	turns := 0
	handler := func(ctx context.Context, chatID int64, text string, images []model.ImageContent, emit func(core.ProgressEvent)) (string, *core.TurnStats, error) {
		mu.Lock()
		defer mu.Unlock()
		turns++
		gotText = text
		gotOrigin, gotOK = origin.FromContext(ctx)
		return "ok", nil, nil
	}
	cancel, errCh := runPollStream(t, g, handler)
	defer stopPollStream(t, cancel, errCh)

	waitFor(t, "turn after location share", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return turns == 1
	})
	mu.Lock()
	defer mu.Unlock()
	if !gotOK || !gotOrigin.HasCoords || gotOrigin.Lat != 1.29 || gotOrigin.Lon != 103.85 {
		t.Errorf("turn origin = %+v ok=%v, want shared coords in ctx", gotOrigin, gotOK)
	}
	if !strings.Contains(gotText, `origin:"shared"`) || !strings.Contains(gotText, "কাছে মসজিদ") {
		t.Errorf("turn text = %q, want coordinate-free origin note + user text", gotText)
	}
	if strings.Contains(gotText, "1.29") || strings.Contains(gotText, "103.85") {
		t.Errorf("turn text leaks coordinates: %q", gotText)
	}
	// Stored per (chat, sender), acked with the keyboard removed, no coords
	// in any sent text.
	if _, ok := store.Get(origin.Key("telegram", "77:77")); !ok {
		t.Error("shared location not stored per (chat, sender)")
	}
	sent, _, _ := fake.snapshot()
	acked := false
	for _, m := range sent {
		if strings.Contains(m.Text, "1.29") || strings.Contains(m.Text, "103.85") {
			t.Errorf("sent text leaks coordinates: %q", m.Text)
		}
		if strings.Contains(m.Text, "📍") {
			acked = true
		}
	}
	if !acked {
		t.Errorf("no location ack sent: %+v", sent)
	}
	kbs := fake.keyboardsSnapshot()
	foundRemove := false
	for _, kb := range kbs {
		if strings.Contains(kb, `"remove_keyboard":true`) {
			foundRemove = true
		}
	}
	if !foundRemove {
		t.Errorf("ack did not remove the reply keyboard: %v", kbs)
	}
}

// Hold the first queue ticket until both updates have been dispatched.
// This proves a future share cannot overtake an earlier queued text turn,
// independent of goroutine scheduling. The complementary test above checks
// that a later text turn sees a preceding share.
func TestLocationShareDoesNotOvertakeEarlierTurn(t *testing.T) {
	store := origin.NewStore(nil)
	textUpd := Update{UpdateID: 1, Message: &TGMessage{
		MessageID: 1, Chat: TGChat{ID: 77}, From: &TGUser{ID: 77},
		Text: "hello",
	}}
	fake := &streamFake{updates: []Update{textUpd, mediaUpdate(2, 77, 77, "location")}}
	srv := httptest.NewServer(fake)
	defer srv.Close()
	g, err := NewTelegramGateway(testToken, WithBaseURL(srv.URL), WithAllowAll(time.Hour), WithOriginStore(store))
	if err != nil {
		t.Fatal(err)
	}

	queue := g.ticketQueueFor(77)
	barrier := queue.take()
	released := false
	origins := make(chan bool, 1)
	cancel, errCh := runPollStream(t, g, func(ctx context.Context, _ int64, _ string, _ []model.ImageContent, _ func(core.ProgressEvent)) (string, *core.TurnStats, error) {
		_, ok := origin.FromContext(ctx)
		select {
		case origins <- ok:
		default:
			t.Error("unexpected extra turn")
		}
		return "ok", nil, nil
	})
	defer stopPollStream(t, cancel, errCh)
	defer func() {
		if !released {
			queue.release(barrier)
		}
	}()

	waitFor(t, "text and location dispatch tickets", func() bool {
		queue.mu.Lock()
		defer queue.mu.Unlock()
		return queue.next >= barrier+3
	})
	key := origin.Key("telegram", "77:77")
	if _, ok := store.Get(key); ok {
		t.Fatal("a later share stored before either queued update ran")
	}
	queue.release(barrier)
	released = true
	select {
	case ok := <-origins:
		if ok {
			t.Error("earlier text turn received consent from a later location share")
		}
	case <-time.After(scaledTimeout(5 * time.Second)):
		t.Fatal("earlier text turn did not run")
	}
	waitFor(t, "later share stored", func() bool {
		_, ok := store.Get(key)
		return ok
	})
}

func TestVenueShareStoredWithLabel(t *testing.T) {
	store := origin.NewStore(nil)
	fake := &streamFake{updates: []Update{mediaUpdate(1, 77, 77, "venue")}}
	srv := httptest.NewServer(fake)
	defer srv.Close()
	g, err := NewTelegramGateway(testToken, WithBaseURL(srv.URL), WithAllowAll(time.Hour), WithOriginStore(store))
	if err != nil {
		t.Fatalf("NewTelegramGateway: %v", err)
	}
	handler := func(ctx context.Context, chatID int64, text string, images []model.ImageContent, emit func(core.ProgressEvent)) (string, *core.TurnStats, error) {
		t.Error("venue share must not run a turn")
		return "", nil, nil
	}
	cancel, errCh := runPollStream(t, g, handler)
	defer stopPollStream(t, cancel, errCh)
	waitFor(t, "venue stored", func() bool {
		_, ok := store.Get(origin.Key("telegram", "77:77"))
		return ok
	})
	o, _ := store.Get(origin.Key("telegram", "77:77"))
	if o.Label != "Marina Bay" || !o.HasCoords {
		t.Errorf("venue origin = %+v, want label + coords", o)
	}
}

func TestLocationCommandFlows(t *testing.T) {
	store := origin.NewStore(nil)
	env := &CommandEnv{ChatID: 77, Origins: store}
	requested := false
	env.RequestLocation = func(ctx context.Context, chatID int64) error {
		requested = chatID == 77
		return nil
	}
	r := DefaultRegistry(env)
	dispatch := func(text string) string {
		reply, handled, err := r.Dispatch(context.Background(), env, text)
		if err != nil || !handled {
			t.Fatalf("Dispatch(%q) handled=%v err=%v", text, handled, err)
		}
		return reply
	}
	// No args: native share request; the keyboard message is the reply.
	if reply := dispatch("/location"); reply != "" || !requested {
		t.Errorf("/location reply=%q requested=%v, want keyboard sent, empty reply", reply, requested)
	}
	if reply := dispatch("/location status"); !strings.Contains(reply, "No location") {
		t.Errorf("status before share = %q", reply)
	}
	// Manual place entry is consent without sharing coordinates.
	if reply := dispatch("/location Kaki Bukit Singapore"); !strings.Contains(reply, "Kaki Bukit") {
		t.Errorf("manual place reply = %q", reply)
	}
	o, ok := store.Get(origin.Key("telegram", "77:77"))
	if !ok || o.HasCoords || o.Label != "Kaki Bukit Singapore" {
		t.Errorf("manual origin = %+v ok=%v", o, ok)
	}
	if reply := dispatch("/location status"); !strings.Contains(reply, "Kaki Bukit") {
		t.Errorf("status after manual = %q", reply)
	}
	if reply := dispatch("/location clear"); !strings.Contains(reply, "cleared") {
		t.Errorf("clear reply = %q", reply)
	}
	if _, ok := store.Get(origin.Key("telegram", "77:77")); ok {
		t.Error("origin survived /location clear")
	}
	// Unwired env: honest unavailability, no panic.
	bare := &CommandEnv{ChatID: 77}
	reply, handled, err := DefaultRegistry(bare).Dispatch(context.Background(), bare, "/location")
	if err != nil || !handled || !strings.Contains(reply, "unavailable") {
		t.Errorf("unwired /location = %q handled=%v err=%v", reply, handled, err)
	}
}
