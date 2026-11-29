package install

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// demurrage rewrites a hook into `demurrage run [--sync|--async] -- '<cmd>'`.
func wrap(cmd string) string { return "/d/demurrage run --sync -- '" + cmd + "'" }

// settingsWith registers every hook weir installs, each wrapped by demurrage.
func settingsWith(t *testing.T, bin string) map[string]any {
	t.Helper()
	hooks := map[string]any{}
	for _, spec := range Hooks(bin) {
		list, _ := hooks[spec.Event].([]any)
		hooks[spec.Event] = append(list, map[string]any{
			"matcher": spec.Matcher,
			"hooks":   []any{map[string]any{"type": "command", "command": wrap(spec.Command)}},
		})
	}
	return map[string]any{"hooks": hooks}
}

func TestWrappedEntriesAreSeen(t *testing.T) {
	bin := "/home/x/go/bin/weir"
	s := settingsWith(t, bin)
	specs := Hooks(bin)
	for _, spec := range specs {
		if !hasEntry(s, spec.Event, spec.Command) {
			t.Errorf("hasEntry missed the wrapped %s hook", spec.Event)
		}
	}
	if n := countWeirEntries(s, bin); n != len(specs) {
		t.Errorf("countWeirEntries = %d, want %d (each wrapped hook once)", n, len(specs))
	}
	stripPrefix(s, bin)
	if n := countWeirEntries(s, bin); n != 0 {
		t.Errorf("%d wrapped hook(s) survived uninstall", n)
	}
}

func TestInstallAddsNoDuplicateBesideWrapped(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "weir")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "settings.json")
	b, _ := json.Marshal(settingsWith(t, bin))
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	Install(Options{SettingsPath: path, WeirBin: bin, Stdout: io.Discard, Stderr: io.Discard})
	got, _ := os.ReadFile(path)
	if string(got) != string(b) {
		t.Errorf("Install rewrote settings that already held every hook, wrapped:\n%s", got)
	}
}
