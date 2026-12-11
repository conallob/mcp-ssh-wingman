package tmux

import (
	"os"
	"path/filepath"
	"testing"
)

// useFakeTmux puts a stub "tmux" executable first (and only) on PATH so tests
// can drive every error branch without a real tmux server. Behaviour is
// controlled per subcommand through environment variables:
//
//	FAKE_<CMD>_EXIT  exit status (default 0)
//	FAKE_<CMD>_OUT   text written to stdout
//
// where <CMD> is one of V, HAS, NEW, CAP, DISP, LIST.
func useFakeTmux(t *testing.T, env map[string]string) {
	t.Helper()
	dir := t.TempDir()
	script := `#!/bin/sh
case "$1" in
  -V)               printf '%s' "$FAKE_V_OUT";    exit "${FAKE_V_EXIT:-0}";;
  has-session)      printf '%s' "$FAKE_HAS_OUT";  exit "${FAKE_HAS_EXIT:-0}";;
  new-session)      printf '%s' "$FAKE_NEW_OUT";  exit "${FAKE_NEW_EXIT:-0}";;
  capture-pane)     printf '%s' "$FAKE_CAP_OUT";  exit "${FAKE_CAP_EXIT:-0}";;
  display-message)  printf '%s' "$FAKE_DISP_OUT"; exit "${FAKE_DISP_EXIT:-0}";;
  list-sessions)    printf '%s' "$FAKE_LIST_OUT"; exit "${FAKE_LIST_EXIT:-0}";;
  kill-session)     exit "${FAKE_KILL_EXIT:-0}";;
esac
exit 99
`
	if err := os.WriteFile(filepath.Join(dir, "tmux"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	for k, v := range env {
		t.Setenv(k, v)
	}
}
