package server

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/yldm-ai/dr-terminal/pkg/client"
)

func TestPaneShellDialect(t *testing.T) {
	for _, tc := range []struct {
		command []string
		want    string
	}{
		{[]string{"cmd.exe"}, shellCmd},
		{[]string{`C:\Windows\System32\cmd.exe`, "/k"}, shellCmd},
		{[]string{"pwsh.exe", "-NoLogo"}, shellPowerShell},
		{[]string{"powershell"}, shellPowerShell},
		{[]string{`C:\Program Files\Git\bin\bash.exe`}, shellPOSIX},
		{[]string{"wsl.exe"}, shellPOSIX},
	} {
		if _, got := paneShell(tc.command); got != tc.want {
			t.Errorf("paneShell(%q) = %s, want %s", tc.command, got, tc.want)
		}
	}
	// A pane without a command runs the shell base/terminal picks, which on
	// Windows is PowerShell or cmd.exe.
	if _, got := paneShell(nil); got != shellPowerShell && got != shellCmd {
		t.Errorf("paneShell(nil) = %s, want PowerShell or cmd", got)
	}
}

// TestExecInPaneShells runs dr.terminal.exec in panes of each Windows shell
// and of the default one: output and exit codes come back, and an exit in
// the command ends only the command, not the pane's shell.
func TestExecInPaneShells(t *testing.T) {
	for _, tc := range []struct {
		name    string
		command []string
		ok      string
		fail    string
	}{
		{"cmd", []string{"cmd.exe"}, "echo exec-ok& exit 0", "exit 5"},
		{"powershell", []string{"powershell.exe", "-NoLogo", "-NoProfile"}, "echo exec-ok; exit 0", "exit 5"},
		{"default", nil, "echo exec-ok", "exit 5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
			defer cancel()
			srv := startTestServer(t, Options{StateDir: t.TempDir()})
			cli, err := client.Dial(ctx, "unix://"+srv.SocketPath(), client.DialOptions{})
			if err != nil {
				t.Fatalf("Dial: %v", err)
			}
			defer cli.Close()
			sv, err := cli.CreateSession(ctx, client.CreateSessionParams{Label: tc.name, Command: tc.command})
			if err != nil {
				t.Fatalf("CreateSession: %v", err)
			}
			blkID := sv.Windows[0].FocusedBlockID
			exec := func(command string) (string, int) {
				t.Helper()
				raw, err := cli.RawCall(ctx, "dr.terminal.exec", sv.SessionID, map[string]any{
					"block_id": blkID, "command": command, "timeout_sec": 15,
				})
				if err != nil {
					t.Fatalf("exec %q: %v", command, err)
				}
				var res struct {
					Output   string `json:"output"`
					ExitCode int    `json:"exit_code"`
				}
				_ = json.Unmarshal(raw, &res)
				return res.Output, res.ExitCode
			}
			if out, code := exec(tc.ok); code != 0 || !strings.Contains(out, "exec-ok") {
				t.Fatalf("exec %q = %q, %d; want exec-ok, 0", tc.ok, out, code)
			}
			if _, code := exec(tc.fail); code != 5 {
				t.Fatalf("exec %q exit code = %d, want 5", tc.fail, code)
			}
			// The pane's shell survives the command's exit.
			if out, code := exec(tc.ok); code != 0 || !strings.Contains(out, "exec-ok") {
				t.Fatalf("exec after exit = %q, %d; want exec-ok, 0", out, code)
			}
		})
	}
}
