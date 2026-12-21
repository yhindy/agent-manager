package launch

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/YoanWai/agent-manager/internal/atomicfile"
)

// ensureAntigravityTrust adds cwd to agy's trusted workspaces before it
// starts there. agy asks "Do you trust the contents of this project?" in
// every directory it has not seen, a parent's trust does not cover it, and
// --dangerously-skip-permissions does not skip it, so a session spawned
// into a fresh worktree would sit at that prompt until someone answers it.
func ensureAntigravityTrust(cwd string) error {
	if cwd == "" {
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	return ensureAntigravityTrustFile(filepath.Join(home, ".gemini", "antigravity-cli", "settings.json"), cwd)
}

func ensureAntigravityTrustFile(path, cwd string) error {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		// agy has never run here: its first run sets itself up, prompt included.
		return nil
	}
	if err != nil {
		return err
	}
	settings := map[string]json.RawMessage{}
	if len(bytes.TrimSpace(data)) > 0 {
		if err := json.Unmarshal(data, &settings); err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
	}
	var trusted []string
	if raw, ok := settings["trustedWorkspaces"]; ok {
		if err := json.Unmarshal(raw, &trusted); err != nil {
			return fmt.Errorf("read trustedWorkspaces in %s: %w", path, err)
		}
	}
	want := []string{filepath.Clean(cwd)}
	if resolved, err := filepath.EvalSymlinks(cwd); err == nil && resolved != want[0] {
		want = append(want, resolved)
	}
	added := false
	for _, dir := range want {
		if !slices.Contains(trusted, dir) {
			trusted = append(trusted, dir)
			added = true
		}
	}
	if !added {
		return nil
	}
	raw, err := json.Marshal(trusted)
	if err != nil {
		return err
	}
	settings["trustedWorkspaces"] = raw
	out, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	perm := os.FileMode(0o600)
	if info, err := os.Stat(path); err == nil {
		perm = info.Mode().Perm()
	}
	return atomicfile.WriteFile(path, append(out, '\n'), perm)
}
