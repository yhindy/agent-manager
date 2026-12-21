package launch

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestAntigravityTrustAddsTheDirectoryOnceAndKeepsTheRest(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	worktree := filepath.Join(dir, "worktree")
	if err := os.Mkdir(worktree, 0o755); err != nil {
		t.Fatal(err)
	}
	before := `{"model": "Gemini", "permissions": {"allow": ["command(*)"]}, "trustedWorkspaces": ["/old"]}`
	if err := os.WriteFile(path, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := ensureAntigravityTrustFile(path, worktree); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Model       string              `json:"model"`
		Permissions map[string][]string `json:"permissions"`
		Trusted     []string            `json:"trustedWorkspaces"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("settings no longer parse: %v\n%s", err, data)
	}
	resolved, _ := filepath.EvalSymlinks(worktree)
	if got.Trusted[0] != "/old" || !slices.Contains(got.Trusted, worktree) || !slices.Contains(got.Trusted, resolved) {
		t.Fatalf("trustedWorkspaces = %v, want /old kept and %s added", got.Trusted, worktree)
	}
	if n := len(slices.Compact(slices.Clone(got.Trusted))); n != len(got.Trusted) {
		t.Fatalf("a second launch added the directory again: %v", got.Trusted)
	}
	if got.Model != "Gemini" || !slices.Equal(got.Permissions["allow"], []string{"command(*)"}) {
		t.Fatalf("other settings changed: %s", data)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, want 0600 kept", info.Mode().Perm())
	}
}

func TestAntigravityTrustLeavesAMissingSettingsFileAlone(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := ensureAntigravityTrustFile(path, "/some/dir"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("created %s for an agy that never ran", path)
	}
}

func TestAntigravityTrustRefusesSettingsItCannotRead(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ensureAntigravityTrustFile(path, "/some/dir"); err == nil {
		t.Fatal("rewrote a settings file it could not parse")
	}
	if data, _ := os.ReadFile(path); string(data) != "{not json" {
		t.Fatalf("settings changed to %q", data)
	}
}
