package tmux

import (
	"reflect"
	"strings"
	"testing"
)

func TestFake_CheckTmuxInstalled(t *testing.T) {
	t.Run("exit error means not installed", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_V_EXIT": "1"})
		err := checkTmuxInstalled()
		if err == nil || !strings.Contains(err.Error(), "not installed") {
			t.Errorf("err = %v, want 'not installed'", err)
		}
	})
	t.Run("missing binary", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		err := checkTmuxInstalled()
		if err == nil || !strings.Contains(err.Error(), "failed to verify") {
			t.Errorf("err = %v, want 'failed to verify'", err)
		}
	})
	t.Run("ok", func(t *testing.T) {
		useFakeTmux(t, nil)
		if err := checkTmuxInstalled(); err != nil {
			t.Errorf("err = %v, want nil", err)
		}
	})
}

func TestFake_SessionExists(t *testing.T) {
	tests := []struct {
		name    string
		exit    string
		want    bool
		wantErr bool
	}{
		{"exists", "0", true, false},
		{"missing", "1", false, false},
		{"other failure", "2", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useFakeTmux(t, map[string]string{"FAKE_HAS_EXIT": tt.exit})
			got, err := NewManager("s").SessionExists()
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("SessionExists() = %v, %v; want %v, err=%v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestFake_EnsureSession(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{"tmux not installed", map[string]string{"FAKE_V_EXIT": "1"}, "not installed"},
		{"has-session errors", map[string]string{"FAKE_HAS_EXIT": "2"}, "failed to check session"},
		{"create fails", map[string]string{"FAKE_HAS_EXIT": "1", "FAKE_NEW_EXIT": "1"}, "failed to create tmux session"},
		{"create succeeds", map[string]string{"FAKE_HAS_EXIT": "1"}, ""},
		{"already exists", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useFakeTmux(t, tt.env)
			err := NewManager("s").EnsureSession()
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("err = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestFake_CapturePane(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_CAP_OUT": "hello"})
		got, err := NewManager("s").CapturePane()
		if err != nil || got != "hello" {
			t.Errorf("CapturePane() = %q, %v; want hello, nil", got, err)
		}
	})
	t.Run("session check fails", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_HAS_EXIT": "2"})
		if _, err := NewManager("s").CapturePane(); err == nil || !strings.Contains(err.Error(), "failed to check session") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("session missing", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_HAS_EXIT": "1"})
		if _, err := NewManager("s").CapturePane(); err == nil || !strings.Contains(err.Error(), "does not exist") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("capture fails", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_CAP_EXIT": "1"})
		if _, err := NewManager("s").CapturePane(); err == nil || !strings.Contains(err.Error(), "failed to capture pane") {
			t.Errorf("err = %v", err)
		}
	})
}

func TestFake_GetPaneInfo(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_DISP_OUT": "80,24,/home/x,0\n"})
		got, err := NewManager("s").GetPaneInfo()
		want := map[string]string{"width": "80", "height": "24", "current_path": "/home/x", "pane_index": "0"}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("GetPaneInfo() = %v, %v; want %v", got, err, want)
		}
	})
	t.Run("session check fails", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_HAS_EXIT": "2"})
		if _, err := NewManager("s").GetPaneInfo(); err == nil || !strings.Contains(err.Error(), "failed to check session") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("session missing", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_HAS_EXIT": "1"})
		if _, err := NewManager("s").GetPaneInfo(); err == nil || !strings.Contains(err.Error(), "does not exist") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("display-message fails", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_DISP_EXIT": "1"})
		if _, err := NewManager("s").GetPaneInfo(); err == nil || !strings.Contains(err.Error(), "failed to get pane info") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("malformed output", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_DISP_OUT": "80,24"})
		if _, err := NewManager("s").GetPaneInfo(); err == nil || !strings.Contains(err.Error(), "unexpected pane info format") {
			t.Errorf("err = %v", err)
		}
	})
}

func TestFake_GetScrollbackHistory(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_CAP_OUT": "history"})
		got, err := NewManager("s").GetScrollbackHistory(10)
		if err != nil || got != "history" {
			t.Errorf("GetScrollbackHistory() = %q, %v", got, err)
		}
	})
	t.Run("session check fails", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_HAS_EXIT": "2"})
		if _, err := NewManager("s").GetScrollbackHistory(10); err == nil || !strings.Contains(err.Error(), "failed to check session") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("session missing", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_HAS_EXIT": "1"})
		if _, err := NewManager("s").GetScrollbackHistory(10); err == nil || !strings.Contains(err.Error(), "does not exist") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("capture fails", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_CAP_EXIT": "1"})
		if _, err := NewManager("s").GetScrollbackHistory(10); err == nil || !strings.Contains(err.Error(), "failed to capture scrollback") {
			t.Errorf("err = %v", err)
		}
	})
}

func TestFake_ListSessions(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    []string
		wantErr bool
	}{
		{"several", map[string]string{"FAKE_LIST_OUT": "a\nb\n"}, []string{"a", "b"}, false},
		{"empty output", map[string]string{"FAKE_LIST_OUT": ""}, []string{}, false},
		{"no server", map[string]string{"FAKE_LIST_EXIT": "1"}, []string{}, false},
		{"other failure", map[string]string{"FAKE_LIST_EXIT": "2"}, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useFakeTmux(t, tt.env)
			got, err := ListSessions()
			if (err != nil) != tt.wantErr || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ListSessions() = %v, %v; want %v, err=%v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestFake_KillSession(t *testing.T) {
	useFakeTmux(t, nil)
	if err := NewManager("s").KillSession(); err != nil {
		t.Errorf("KillSession() = %v, want nil", err)
	}
	t.Setenv("FAKE_KILL_EXIT", "1")
	if err := NewManager("s").KillSession(); err == nil {
		t.Error("KillSession() = nil, want error")
	}
}
