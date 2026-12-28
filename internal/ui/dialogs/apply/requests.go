package apply

import (
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/YoanWai/agent-manager/internal/agentsession"
	"github.com/YoanWai/agent-manager/internal/launch"
	"github.com/YoanWai/agent-manager/internal/store"
	uieffects "github.com/YoanWai/agent-manager/internal/ui/effects"
)

type RequestRow struct {
	store.HumanRequest
	Reply, Note      string
	Pending, Missing bool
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
	cli := s.Sources.Config.CLIs[sess.Tool]
	started, err := launch.Of(db, sess, cli)
	if err != nil {
		return nil, err
	}
	turns := cli.Exchanges.Recent(started, sess.AgentSessionID, cleanRequest)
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

var pasteSummary = regexp.MustCompile(`^\[Pasted text #[0-9]+ \+([0-9]+) lines?\]$`)

func requestKey(s string) string { return strings.Join(strings.Fields(s), " ") }

// A focused composer may show just the first visual line. Never match a
// short prefix or choose between different continuations of the same text.
func clippedTurn(key string, keys []string, used []bool) int {
	if utf8.RuneCountInString(key) < 32 {
		return -1
	}
	found := -1
	var continuation string
	for i, k := range keys {
		if !strings.HasPrefix(k, key) || k == key {
			continue
		}
		if continuation != "" && continuation != k {
			return -1
		}
		continuation = k
		if !used[i] {
			found = i
		}
	}
	return found
}

// The paste chip has no identity. Only suggest a unique multiline turn next
// to an anchored request in this same conversation. Never use a relay body.
func pasteTurn(key string, turns []agentsession.Exchange, used []bool, indices []int, pos int) int {
	m := pasteSummary.FindStringSubmatch(key)
	if m == nil {
		return -1
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n < 2 {
		return -1
	}
	low, high := 0, len(turns)
	for j := pos - 1; j >= 0; j-- {
		if indices[j] >= 0 {
			high = indices[j]
			break
		}
	}
	for j := pos + 1; j < len(indices); j++ {
		if indices[j] >= 0 {
			low = indices[j] + 1
			break
		}
	}
	if low == 0 && high == len(turns) {
		return -1
	}
	found := -1
	for i := low; i < high; i++ {
		lines := 1 + strings.Count(turns[i].Prompt, "\n")
		if used[i] || lines < n || lines-n > 2 {
			continue
		}
		if found >= 0 {
			return -1
		}
		found = i
	}
	return found
}

func pairedRow(r store.HumanRequest, t agentsession.Exchange, note string) RequestRow {
	r.Prompt = t.Prompt
	if t.Shared {
		if note != "" {
			note += " · "
		}
		note += "Shared reply to multiple prompts in this turn"
	}
	return RequestRow{HumanRequest: r, Reply: t.Reply, Note: note, Pending: t.Pending}
}

func mergeRequests(saved []store.HumanRequest, turns []agentsession.Exchange) []RequestRow {
	// Match newest to newest, reserving all exact matches before trying
	// incomplete composer text. A saved prompt can own at most one turn.
	keys := make([]string, len(turns))
	matches := make(map[string][]int)
	for i, t := range turns {
		keys[i] = requestKey(t.Prompt)
		matches[keys[i]] = append(matches[keys[i]], i)
	}
	used := make([]bool, len(turns))
	indices := make([]int, len(saved))
	notes := make([]string, len(saved))
	for j, r := range saved {
		indices[j] = -1
		if store.IsAgentDelivery(r.Prompt) {
			continue
		}
		key := requestKey(r.Prompt)
		if ids := matches[key]; len(ids) > 0 {
			i := ids[len(ids)-1]
			matches[key] = ids[:len(ids)-1]
			indices[j], used[i] = i, true
		}
	}
	anchors := append([]int(nil), indices...)
	for j, r := range saved {
		if indices[j] >= 0 || store.IsAgentDelivery(r.Prompt) {
			continue
		}
		key := requestKey(r.Prompt)
		if i := clippedTurn(key, keys, used); i >= 0 {
			indices[j], used[i], notes[j] = i, true, "Matched by the visible first line"
		} else if i := pasteTurn(key, turns, used, anchors, j); i >= 0 {
			indices[j], used[i], notes[j] = i, true, "Possible paste match · check the full prompt"
		}
	}

	var rows, closed []RequestRow
	for j, r := range saved {
		if store.IsAgentDelivery(r.Prompt) {
			continue
		}
		row := RequestRow{HumanRequest: r}
		if i := indices[j]; i >= 0 {
			row = pairedRow(r, turns[i], notes[j])
		} else if j > 0 && indices[j-1] >= 0 && r.Prompt == saved[j-1].Prompt && keys[indices[j-1]] == requestKey(r.Prompt) {
			// The CLI can coalesce a repeated submission. Make clear that
			// there was only one transcript entry, not two distinct answers.
			row = pairedRow(r, turns[indices[j-1]], "Repeated prompt · showing the same recorded turn")
		} else {
			row.Missing = true
		}
		if r.Handled {
			closed = append(closed, row)
		} else {
			rows = append(rows, row)
		}
	}
	for i := len(turns) - 1; i >= 0; i-- {
		if !used[i] {
			rows = append(rows, pairedRow(store.HumanRequest{}, turns[i], ""))
		}
	}
	return append(rows, closed...)
}
