package server

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

// Shell dialects ExecInPane can wrap a command for.
const (
	shellPOSIX      = "posix"
	shellPowerShell = "powershell"
	shellCmd        = "cmd"
)

// paneShell names the shell a pane runs and its dialect: command's program,
// or for a pane started without one, the shell base/terminal picks on
// Windows (pwsh, Windows PowerShell, %COMSPEC%, cmd.exe).
func paneShell(command []string) (program, dialect string) {
	if len(command) > 0 {
		program = command[0]
	} else {
		for _, name := range []string{"pwsh.exe", "powershell.exe", os.Getenv("COMSPEC"), "cmd.exe"} {
			if name == "" {
				continue
			}
			if p, err := exec.LookPath(name); err == nil {
				program = p
				break
			}
		}
	}
	base := strings.ToLower(strings.TrimSuffix(filepath.Base(program), filepath.Ext(program)))
	switch base {
	case "pwsh", "powershell":
		return program, shellPowerShell
	case "cmd":
		return program, shellCmd
	default:
		return program, shellPOSIX
	}
}

// execWrapper is the line ExecInPane types into a pane: it prints
// "__<token>_BEGIN__" on a line of its own, runs command in a child of the
// pane's shell (as POSIX's subshell, so an exit in it ends only the
// command), and prints "__<token>_END_<exit code>__". The markers are
// spelled so the echoed input line never contains them.
func execWrapper(program, dialect, token, command string) string {
	switch dialect {
	case shellPowerShell:
		// -EncodedCommand takes the command as base64 UTF-16LE, so it
		// needs no quoting, and $LASTEXITCODE is the child's exit code.
		units := utf16.Encode([]rune(command))
		raw := make([]byte, 0, len(units)*2)
		for _, u := range units {
			raw = append(raw, byte(u), byte(u>>8))
		}
		exe := strings.ReplaceAll(program, "'", "''")
		return fmt.Sprintf(
			"Write-Host ('__%s'+'_BEGIN__'); & '%s' -NoLogo -NoProfile -EncodedCommand %s; Write-Host ('__%s_END_'+$LASTEXITCODE+'__')\r",
			token, exe, base64.StdEncoding.EncodeToString(raw), token,
		)
	case shellCmd:
		// The caret keeps the echoed line from spelling the markers;
		// %^errorlevel% is left alone as the line is read and expanded
		// by call after the command ran.
		return fmt.Sprintf(
			"echo __%s^_BEGIN__& cmd /d /s /c \"%s\"& call echo __%s^_END_%%^errorlevel%%__\r",
			token, command, token,
		)
	default:
		return fmt.Sprintf(
			"printf '\\n__%s''_BEGIN__\\n'; ( %s ); __dr_ec=$?; printf '\\n__%s''_END_%%d__\\n' \"$__dr_ec\"\r",
			token, command, token,
		)
	}
}
