//go:build !js && !ios && !android

package main

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/yldm-ai/dr-terminal/apps/terminal/internal/state"
	"github.com/yldm-ai/dr-terminal/pkg/client"
	"github.com/yldm-ai/dr-terminal/pkg/server"
)

func launchOptions() state.Options {
	socketFlag := flag.String("socket", "", "DR Terminal Unix socket path")
	serverFlag := flag.String("server", "", "DR Terminal server address (unix://, tcp://, ws://, ssh://)")
	tokenFlag := flag.String("token", "", "Bearer token for remote DR Terminal server")
	wsFlag := flag.String("ws", "", "Optional WebSocket listen address for embedded DR Terminal server (e.g. 127.0.0.1:7502)")
	demoFlag := flag.Bool("demo", false, "Run with interactive in-process demo shell")
	standaloneFlag := flag.Bool("standalone", false, "Run with direct local PTYs without connecting to a DR Terminal server")
	flag.Parse()

	addr := *serverFlag
	if addr == "" {
		addr = *socketFlag
	}
	if addr == "" {
		addr = os.Getenv("DR_SERVER")
	}
	if addr == "" {
		addr = os.Getenv("DR_SOCKET")
	}
	token := *tokenFlag
	if token == "" {
		token = os.Getenv("DR_TOKEN")
	}
	wsAddr := *wsFlag
	if wsAddr == "" {
		wsAddr = os.Getenv("DR_WS")
	}

	// Default desktop behavior: connect to existing local DR Terminal server or start a persistent one
	// on the local dr socket so GUI and `dr` CLI share live sessions.
	var ensureLocal func() bool
	if addr == "" && !*demoFlag && !*standaloneFlag {
		sockPath := client.DefaultSocketPath()
		if sockPath != "" {
			ensureLocal = func() bool {
				return ensureLocalServer(sockPath, wsAddr, token)
			}
			if ensureLocal() {
				addr = "unix://" + sockPath
			}
		}
	}

	return state.Options{
		ServerAddr:        addr,
		ServerToken:       token,
		DemoMode:          *demoFlag,
		EnsureLocalServer: ensureLocal,
	}
}

func bundledGhosttyVT() string {
	exe, err := os.Executable()
	if err != nil || exe == "" {
		return ""
	}
	dir := filepath.Dir(exe)
	for _, cand := range []string{
		filepath.Join(dir, "..", "Frameworks", "libghostty-vt.dylib"),
		filepath.Join(dir, "libghostty-vt.dylib"),
		filepath.Join(dir, "libghostty-vt.so"),
	} {
		if fi, err := os.Stat(cand); err == nil && fi.Mode().IsRegular() {
			return cand
		}
	}
	return ""
}

// findStandaloneDrCLI finds the dr CLI: the one installed beside the app
// first, so the app starts the server of its own version, then any on PATH.
func findStandaloneDrCLI() string {
	if exe, err := os.Executable(); err == nil && exe != "" {
		cand := filepath.Join(filepath.Dir(exe), "dr.exe")
		if fi, err := os.Stat(cand); err == nil && fi.Mode().IsRegular() {
			return cand
		}
	}
	if p, err := exec.LookPath("dr"); err == nil && p != "" {
		return p
	}
	return ""
}

func ensureLocalServer(sockPath, wsAddr, token string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Millisecond)
	defer cancel()
	if c, err := client.Dial(ctx, "unix://"+sockPath, client.DialOptions{Timeout: 500 * time.Millisecond}); err == nil {
		_ = c.Close()
		return true
	}

	// Prefer spawning an independent detached `dr` CLI daemon when installed so closing
	// or upgrading DR Terminal.app never kills persistent sessions or sibling windows.
	if cliBin := findStandaloneDrCLI(); cliBin != "" {
		ws := wsAddr
		if ws == "" {
			ws = "0.0.0.0:7502"
		}
		args := []string{"--socket", sockPath, "server", "start", "--ws", ws}
		if token != "" {
			args = append(args, "--token", token)
		}
		startCtx, startCancel := context.WithTimeout(context.Background(), 4*time.Second)
		cmd := exec.CommandContext(startCtx, cliBin, args...)
		if libPath := bundledGhosttyVT(); libPath != "" {
			cmd.Env = append(os.Environ(), "NSGO_GHOSTTY_VT="+libPath)
		}
		err := cmd.Run()
		startCancel()
		if err == nil {
			dialCtx, dialCancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
			c, derr := client.Dial(dialCtx, "unix://"+sockPath, client.DialOptions{Timeout: 600 * time.Millisecond})
			dialCancel()
			if derr == nil {
				_ = c.Close()
				return true
			}
		}
	}

	stateDir := filepath.Dir(sockPath)
	start := func(ws string) bool {
		srv, err := server.New(server.Options{
			SocketPath:      sockPath,
			WSAddr:          ws,
			Token:           token,
			StateDir:        stateDir,
			RestoreSessions: true,
			Version:         "0.1.1",
		})
		if err != nil {
			return false
		}
		return srv.Start(context.Background()) == nil
	}

	if wsAddr != "" {
		return start(wsAddr)
	}
	if start("0.0.0.0:7502") {
		return true
	}
	return start("0.0.0.0:0")
}
