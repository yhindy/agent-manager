package sessioncmd

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/YoanWai/agent-manager/internal/lifecyclehook"
	"github.com/YoanWai/agent-manager/internal/store"
)

// sendCheckTimeout bounds how long one send waits for the user's check.
const sendCheckTimeout = 5 * time.Second

type sendCheckParty struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Group     string `json:"group"`
	SpawnedBy string `json:"spawned_by"`
}

type sendCheckInput struct {
	Sender  sendCheckParty `json:"sender"`
	Target  sendCheckParty `json:"target"`
	Message string         `json:"message"`
}

func checkParty(sess store.Session) sendCheckParty {
	return sendCheckParty{ID: sess.ID, Name: sess.Name, Group: sess.Group, SpawnedBy: sess.SpawnedBy}
}

// checkSend asks the command in send_check whether a message may be queued.
// Only its explicit refusal stops one: a check that is missing, broken or
// slow is recorded as a hook failure and the message goes out, since agents
// that cannot reach each other are worse than one message too many.
func (r *runtime) checkSend(sender, target store.Session, message string) error {
	path, err := r.store.Setting(store.SendCheckKey)
	if err != nil {
		return err
	}
	if path = strings.TrimSpace(path); path == "" {
		return nil
	}
	input, err := json.Marshal(sendCheckInput{Sender: checkParty(sender), Target: checkParty(target), Message: message})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), sendCheckTimeout)
	defer cancel()
	reason, refused, err := lifecyclehook.Check(ctx, path, input)
	if refused {
		if reason == "" {
			reason = "the send_check command refused this message"
		}
		return errors.New(reason)
	}
	if err != nil {
		return r.store.AddHookFailure(store.HookFailure{
			At: time.Now(), Event: store.SendCheckKey, Session: sender.ID, Command: path, Reason: err.Error(),
		})
	}
	return nil
}
