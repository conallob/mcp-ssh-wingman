package server

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/conall-obrien/mcp-ssh-wingman/internal/mcp"
)

// useFakeTmux installs a stub "tmux" as the only executable on PATH. See
// internal/tmux/fake_test.go for the FAKE_* environment variables.
func useFakeTmux(t *testing.T, env map[string]string) {
	t.Helper()
	dir := t.TempDir()
	script := `#!/bin/sh
case "$1" in
  -V)               exit "${FAKE_V_EXIT:-0}";;
  has-session)      exit "${FAKE_HAS_EXIT:-0}";;
  new-session)      exit "${FAKE_NEW_EXIT:-0}";;
  capture-pane)     printf '%s' "$FAKE_CAP_OUT";  exit "${FAKE_CAP_EXIT:-0}";;
  display-message)  printf '%s' "$FAKE_DISP_OUT"; exit "${FAKE_DISP_EXIT:-0}";;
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

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func toolReq(name string, args map[string]any) *mcp.JSONRPCRequest {
	p := map[string]any{"name": name}
	if args != nil {
		p["arguments"] = args
	}
	return &mcp.JSONRPCRequest{JSONRPC: "2.0", ID: 1, Method: "tools/call", Params: p}
}

func resReq(uri string) *mcp.JSONRPCRequest {
	return &mcp.JSONRPCRequest{JSONRPC: "2.0", ID: 1, Method: "resources/read", Params: map[string]any{"uri": uri}}
}

func TestFake_Start_SetupFailure(t *testing.T) {
	useFakeTmux(t, map[string]string{"FAKE_V_EXIT": "1"})
	out := &bytes.Buffer{}
	err := NewServer("s", &bytes.Buffer{}, out).Start()
	if err == nil || !strings.Contains(err.Error(), "failed to setup tmux session") {
		t.Fatalf("Start() err = %v", err)
	}
	if !strings.Contains(out.String(), "-32603") {
		t.Errorf("output = %q, want JSON-RPC internal error", out.String())
	}
}

func TestFake_Start_DecodeError(t *testing.T) {
	useFakeTmux(t, nil)
	err := NewServer("s", strings.NewReader("{not json"), &bytes.Buffer{}).Start()
	if err == nil || !strings.Contains(err.Error(), "failed to decode request") {
		t.Errorf("Start() err = %v", err)
	}
}

func TestFake_Start_EncodeError(t *testing.T) {
	useFakeTmux(t, nil)
	in := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}` + "\n")
	err := NewServer("s", in, failWriter{}).Start()
	if err == nil || !strings.Contains(err.Error(), "failed to encode response") {
		t.Errorf("Start() err = %v", err)
	}
}

func TestFake_Start_ServesRequests(t *testing.T) {
	useFakeTmux(t, map[string]string{"FAKE_CAP_OUT": "screen"})
	in := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n" +
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"read_terminal"}}` + "\n")
	out := &bytes.Buffer{}
	if err := NewServer("s", in, out).Start(); err != nil {
		t.Fatalf("Start() = %v", err)
	}
	if got := strings.Count(out.String(), "\n"); got != 2 {
		t.Errorf("got %d responses, want 2: %s", got, out.String())
	}
	if !strings.Contains(out.String(), "screen") {
		t.Errorf("output = %q, want terminal content", out.String())
	}
}

func TestFake_CallTool(t *testing.T) {
	tests := []struct {
		name     string
		env      map[string]string
		req      *mcp.JSONRPCRequest
		wantText string
		wantErr  bool // tool-level error result (IsError)
	}{
		{"read_terminal ok", map[string]string{"FAKE_CAP_OUT": "abc"}, toolReq("read_terminal", nil), "abc", false},
		{"read_terminal error", map[string]string{"FAKE_CAP_EXIT": "1"}, toolReq("read_terminal", nil), "Error:", true},
		{"read_scrollback float", map[string]string{"FAKE_CAP_OUT": "hist"}, toolReq("read_scrollback", map[string]any{"lines": 5.0}), "hist", false},
		{"read_scrollback default", map[string]string{"FAKE_CAP_OUT": "hist"}, toolReq("read_scrollback", nil), "hist", false},
		{"read_scrollback ignores bad type", map[string]string{"FAKE_CAP_OUT": "hist"}, toolReq("read_scrollback", map[string]any{"lines": "x"}), "hist", false},
		{"read_scrollback error", map[string]string{"FAKE_CAP_EXIT": "1"}, toolReq("read_scrollback", nil), "Error:", true},
		{"get_terminal_info ok", map[string]string{"FAKE_DISP_OUT": "80,24,/tmp,1"}, toolReq("get_terminal_info", nil), "Width: 80", false},
		{"get_terminal_info error", map[string]string{"FAKE_DISP_EXIT": "1"}, toolReq("get_terminal_info", nil), "Error:", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useFakeTmux(t, tt.env)
			res, err := NewServer("s", nil, nil).callTool(tt.req)
			if err != nil {
				t.Fatalf("callTool() err = %v", err)
			}
			if res.IsError != tt.wantErr {
				t.Errorf("IsError = %v, want %v", res.IsError, tt.wantErr)
			}
			if len(res.Content) != 1 || !strings.Contains(res.Content[0].Text, tt.wantText) {
				t.Errorf("content = %+v, want text containing %q", res.Content, tt.wantText)
			}
		})
	}
}

func TestCallTool_ProtocolErrors(t *testing.T) {
	srv := NewServer("s", nil, nil)
	tests := []struct {
		name string
		req  *mcp.JSONRPCRequest
		want string
	}{
		{"unknown tool", toolReq("nope", nil), "unknown tool"},
		{"unmarshalable params", &mcp.JSONRPCRequest{Params: make(chan int)}, "failed to marshal params"},
		{"wrong params shape", &mcp.JSONRPCRequest{Params: "a string"}, "failed to unmarshal tool request"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := srv.callTool(tt.req); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestFake_ReadResource(t *testing.T) {
	t.Run("current ok", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_CAP_OUT": "screen"})
		res, err := NewServer("s", nil, nil).readResource(resReq("terminal://current"))
		if err != nil || res.Contents[0].Text != "screen" {
			t.Errorf("readResource() = %+v, %v", res, err)
		}
	})
	t.Run("current error", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_CAP_EXIT": "1"})
		if _, err := NewServer("s", nil, nil).readResource(resReq("terminal://current")); err == nil {
			t.Error("want error")
		}
	})
	t.Run("info ok", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_DISP_OUT": "80,24,/tmp,1"})
		res, err := NewServer("s", nil, nil).readResource(resReq("terminal://info"))
		if err != nil || !strings.Contains(res.Contents[0].Text, "80x24") {
			t.Errorf("readResource() = %+v, %v", res, err)
		}
	})
	t.Run("info error", func(t *testing.T) {
		useFakeTmux(t, map[string]string{"FAKE_DISP_EXIT": "1"})
		if _, err := NewServer("s", nil, nil).readResource(resReq("terminal://info")); err == nil {
			t.Error("want error")
		}
	})
}

func TestReadResource_ProtocolErrors(t *testing.T) {
	srv := NewServer("s", nil, nil)
	tests := []struct {
		name string
		req  *mcp.JSONRPCRequest
		want string
	}{
		{"unknown resource", resReq("terminal://nope"), "unknown resource"},
		{"unmarshalable params", &mcp.JSONRPCRequest{Params: make(chan int)}, "failed to marshal params"},
		{"wrong params shape", &mcp.JSONRPCRequest{Params: "a string"}, "failed to unmarshal resource request"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := srv.readResource(tt.req); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestHandleRequest_ErrorResponses(t *testing.T) {
	srv := NewServer("s", nil, nil)
	for _, req := range []*mcp.JSONRPCRequest{toolReq("nope", nil), resReq("terminal://nope")} {
		resp := srv.handleRequest(req)
		if resp.Error == nil || resp.Error.Code != -32603 {
			t.Errorf("%s: response = %+v, want -32603 error", req.Method, resp)
		}
	}
}
