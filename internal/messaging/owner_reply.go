package messaging

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/irfan/orion/internal/core"
	"github.com/irfan/orion/internal/model"
)

// OwnerFooter keeps route diagnostics in the turn log. Cache hits are a
// subset of prompt tokens, never added to the total.
func OwnerFooter(s *core.TurnStats) string {
	if s == nil {
		return ""
	}
	if s.UsageUnknown || s.Tokens < 0 || (s.Tokens == 0 && s.UsageSource == "") {
		return "— tokens UNKNOWN"
	}
	text := "— " + formatThousands(s.Tokens) + " tokens"
	if s.UsageSource == model.UsageSourceEstimated || s.UsageSource == model.UsageSourceMixed {
		text += " (est.)"
	}
	if s.CacheReported && s.CacheHitTokens >= 0 && s.CacheHitTokens <= s.Tokens {
		text += fmt.Sprintf(" · %s cached", formatThousands(s.CacheHitTokens))
	}
	return text
}

type finalEntity struct {
	Type   string `json:"type"`
	Offset int    `json:"offset"`
	Length int    `json:"length"`
}

var boldPair = regexp.MustCompile("\\*\\*([^*\n`]+)\\*\\*")

// Interpret only balanced strong emphasis outside literal code. All
// model text goes to Telegram as text, never as executable HTML or links.
// Telegram offsets count UTF-16 units even after astral emoji.
func finalEntities(raw string) (string, []finalEntity) {
	if !strings.Contains(raw, "**") {
		return raw, nil
	}
	var b strings.Builder
	var entities []finalEntity
	units := 0
	literal := false
	write := func(s string) { b.WriteString(s); units += telegramUTF16Units([]rune(s)) }
	for _, line := range strings.SplitAfter(raw, "\n") {
		if strings.Contains(line, "```") {
			if strings.Count(line, "```")%2 != 0 {
				literal = !literal
			}
			write(line)
			continue
		}
		if literal {
			write(line)
			continue
		}
		at := 0
		for _, m := range boldPair.FindAllStringSubmatchIndex(line, -1) {
			if strings.Count(line[at:m[0]], "`")%2 != 0 || (m[0] > 0 && (line[m[0]-1] == '\\' || line[m[0]-1] == '*')) || (m[1] < len(line) && line[m[1]] == '*') {
				continue
			}
			content := line[m[2]:m[3]]
			if strings.TrimSpace(content) == "" {
				continue
			}
			write(line[at:m[0]])
			start := units
			write(content)
			if len(entities) < 100 {
				entities = append(entities, finalEntity{"bold", start, units - start})
			}
			at = m[1]
		}
		write(line[at:])
	}
	return b.String(), entities
}

// Split the rendered text first, clipping formatting at chunk edges.
func (g *TelegramGateway) deliverAnswer(ctx context.Context, chatID, msgID int64, raw string) error {
	if raw == "" {
		return nil
	}
	text, entities := finalEntities(raw)
	offset := 0
	for i, chunk := range splitMessage(text) {
		end := offset + telegramUTF16Units([]rune(chunk))
		var spans []finalEntity
		for _, e := range entities {
			start, stop := max(offset, e.Offset), min(end, e.Offset+e.Length)
			if start < stop {
				spans = append(spans, finalEntity{e.Type, start - offset, stop - start})
			}
		}
		id := int64(0)
		if i == 0 {
			id = msgID
		}
		err := g.answerChunk(ctx, chatID, id, chunk, spans)
		if err != nil {
			if i == 0 {
				return err
			}
			// Never retry the whole answer after its first chunk landed.
			g.logf("telegram final follow-up chunk %d failed: %v", i+1, err)
			return nil
		}
		offset = end
	}
	return nil
}

func (g *TelegramGateway) answerChunk(ctx context.Context, chatID, id int64, text string, entities []finalEntity) error {
	if len(entities) > 0 {
		method := "sendMessage"
		if id != 0 {
			method = "editMessageText"
		}
		_, err := g.call(ctx, method, nil, struct {
			ChatID    int64         `json:"chat_id"`
			MessageID int64         `json:"message_id,omitempty"`
			Text      string        `json:"text"`
			Entities  []finalEntity `json:"entities"`
		}{chatID, id, text, entities})
		if err == nil || (id != 0 && strings.Contains(err.Error(), "message is not modified")) {
			return nil
		}
		// A parse rejection is definitive. An ambiguous send failure isn't.
		if !isParseEntitiesError(err) {
			return err
		}
	}
	if id == 0 {
		return g.sendMessageOnce(ctx, chatID, text)
	}
	return g.EditMessageTextPlain(ctx, chatID, id, text)
}
