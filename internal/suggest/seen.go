package suggest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var unsafeSID = regexp.MustCompile(`[^A-Za-z0-9_-]`)

// seenPath is where a session's already-shown advisory rule names live, one
// per line, under the user cache dir. Empty when there is no session id or
// no cache dir, which turns the once-per-session trim off.
func seenPath(sessionID string) string {
	if sessionID == "" {
		return ""
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "weir", "seen-"+unsafeSID.ReplaceAllString(sessionID, "_"))
}

// splitSeen splits advisory rules into the ones this session has not been
// shown yet and the ones it has, and records the new ones, so each rule's
// full text reaches a session once and later hits cost one line.
func splitSeen(sessionID string, rules []Rule) (fresh, repeat []Rule) {
	path := seenPath(sessionID)
	if path == "" {
		return rules, nil
	}
	seen := map[string]bool{}
	if b, err := os.ReadFile(path); err == nil {
		for _, n := range strings.Fields(string(b)) {
			seen[n] = true
		}
	}
	for _, r := range rules {
		if seen[r.Name] {
			repeat = append(repeat, r)
		} else {
			fresh = append(fresh, r)
		}
	}
	if len(fresh) > 0 {
		_ = os.MkdirAll(filepath.Dir(path), 0o700)
		if f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
			for _, r := range fresh {
				fmt.Fprintln(f, r.Name)
			}
			f.Close()
		}
	}
	return fresh, repeat
}
