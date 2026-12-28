package agentsession

import (
	"os"
	"strings"
)

// Exchange contains only the user's text and the last visible answer before
// the next input. A hidden delivery also ends the preceding exchange.
type Exchange struct {
	Prompt, Reply string
	Shared        bool
	Pending       bool
}

// The roles an ExchangeLog gives a record: what the user typed, a visible
// answer, and the bounds of a task a CLI runs several prompts in.
const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleTaskStart = "start"
	RoleTaskEnd   = "end"
)

// ExchangeLog is how a CLI's record of a conversation is read back as the
// exchanges in it.
type ExchangeLog struct {
	// Path is the file holding one conversation of a launch.
	Path func(launch Launch, id string) (string, error)
	// Record is the role and text of one line, both empty for a line that is
	// neither typed text nor a visible answer. A user record with no text is
	// an input nobody typed, and still ends the exchange before it.
	Record func(line string) (role, text string)
}

// Recent is the newest exchanges of conversation id. clean returns the text
// to show for a prompt, or "" for one the user did not write.
func (l *ExchangeLog) Recent(launch Launch, id string, clean func(string) string) []Exchange {
	if l == nil || !ValidSessionID(id) {
		return nil
	}
	path, err := l.Path(launch, id)
	if err != nil {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	// Only loaded on demand. Skip the first partial record of a long log.
	start := max(0, info.Size()-(8<<20))
	raw := make([]byte, info.Size()-start)
	if _, err = file.ReadAt(raw, start); err != nil {
		return nil
	}
	data := string(raw)
	if start > 0 {
		_, data, _ = strings.Cut(data, "\n")
	}
	var turns []Exchange
	// Codex can accept several user messages within a single running task.
	// Only an explicit task boundary allows sharing its final answer.
	first := -1
	inTask := false
	for line := range strings.SplitSeq(data, "\n") {
		role, value := l.Record(line)
		switch role {
		case RoleTaskStart, RoleTaskEnd:
			first = -1
			inTask = role == RoleTaskStart
		case RoleUser:
			prompt := clean(value)
			if prompt == "" {
				first = -1
				continue
			}
			if !inTask || first < 0 || turns[first].Reply != "" {
				first = len(turns)
			}
			turns = append(turns, Exchange{Prompt: prompt})
		case RoleAssistant:
			if first < 0 || value == "" {
				continue
			}
			for i := first; i < len(turns); i++ {
				turns[i].Reply = value
				turns[i].Shared = len(turns)-first > 1
			}
		}
	}
	if first >= 0 {
		for i := first; i < len(turns); i++ {
			turns[i].Pending = turns[i].Reply == ""
		}
	}
	return turns[max(0, len(turns)-100):]
}
