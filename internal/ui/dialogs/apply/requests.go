package apply

import (
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/agentsession"
	"github.com/YoanWai/agent-manager/internal/launch"
	"github.com/YoanWai/agent-manager/internal/store"
	uieffects "github.com/YoanWai/agent-manager/internal/ui/effects"
)

type RequestRow struct {
	store.HumanRequest
	Reply string
}

type RequestsEffect struct {
	SessionID string
	Created   time.Time
	Gen       uint64
	Toggle    store.HumanRequest
}

func (RequestsEffect) EffectName() string { return "your requests" }

func (e RequestsEffect) Run(s Services) (uieffects.Result, error) {
	db := s.Sources.Store
	sess, err := db.Get(e.SessionID)
	if err != nil {
		return nil, err
	}
	if !sess.CreatedAt.Equal(e.Created) {
		return nil, store.ErrSessionGone
	}
	if e.Toggle.ID != 0 {
		err = db.SetRequestHandled(sess.ID, e.Toggle.ID, !e.Toggle.Handled)
	} else if e.Toggle.Prompt != "" {
		err = db.TrackRequest(sess, e.Toggle.Prompt)
	}
	if err != nil {
		return nil, err
	}
	saved, err := db.HumanRequests(sess.ID)
	if err != nil {
		return nil, err
	}
	style := s.Sources.Config.Tools[sess.Tool].SessionReport
	turns := agentsession.RecentExchanges(style, sess.Cwd, sess.AgentSessionID, cleanRequest)
	if sess.SpawnedBy != "" && len(turns) > 0 && strings.TrimSpace(launch.DeliveredPrompt(sess.LaunchPrompt)) == turns[0].Prompt {
		turns = turns[1:]
	}
	return mergeRequests(saved, turns), nil
}

func cleanRequest(raw string) string {
	text := strings.TrimSpace(launch.DeliveredPrompt(strings.TrimSpace(raw)))
	if store.IsAgentDelivery(text) {
		return ""
	}
	for _, pre := range []string{"<subagent_notification", "<task-notification>", "<teammate-message", "<local-command-", "<command-name>", "<system-reminder>", "<turn_aborted>", "[Request interrupted by user", "This session is being continued from a previous conversation"} {
		if strings.HasPrefix(text, pre) {
			return ""
		}
	}
	return text
}

// Match newest to newest, once per occurrence. Repeating a prompt is
// meaningful. An unrelated reply must never make a request look handled.
func mergeRequests(saved []store.HumanRequest, turns []agentsession.Exchange) []RequestRow {
	norm := func(text string) string { return strings.Join(strings.Fields(text), " ") }
	matches := map[string][]int{}
	for i, t := range turns {
		key := norm(t.Prompt)
		matches[key] = append(matches[key], i)
	}
	var rows, closed []RequestRow
	for _, r := range saved {
		if store.IsAgentDelivery(r.Prompt) {
			continue
		}
		row := RequestRow{HumanRequest: r}
		key := norm(r.Prompt)
		if ids := matches[key]; len(ids) > 0 {
			i := ids[len(ids)-1]
			matches[key] = ids[:len(ids)-1]
			row.Reply = turns[i].Reply
			turns[i].Prompt = ""
		}
		if r.Handled {
			closed = append(closed, row)
		} else {
			rows = append(rows, row)
		}
	}
	for i := len(turns) - 1; i >= 0; i-- {
		t := turns[i]
		if t.Prompt != "" {
			rows = append(rows, RequestRow{HumanRequest: store.HumanRequest{Prompt: t.Prompt}, Reply: t.Reply})
		}
	}
	return append(rows, closed...)
}
