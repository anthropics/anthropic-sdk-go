//go:build unix

package secureprocess

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWatchdogStartup(t *testing.T) {
	for _, failure := range []string{"stdin", "start", "none"} {
		t.Run(failure, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })
			work := t.TempDir()
			watch := startWatchdog
			if failure != "none" {
				watch = func(_ int, output []*os.File) *exec.Cmd {
					cmd := exec.Command(filepath.Join(work, "missing-watchdog"))
					if failure == "stdin" {
						cmd.Stdin = strings.NewReader("")
					}
					return startWatchdogCommand(cmd, output)
				}
			}
			r, w, err := os.Pipe()
			require.NoError(t, err)
			defer r.Close()
			defer w.Close()
			program := Program{file: "/bin/bash", argv0: "bash", name: "bash"}
			options := childOptions{
				dir: work, ownSession: true, isSession: true,
				stdio: stdio{out: w}, watched: []*os.File{r},
			}
			c, err := startChildWithWatchdog(program, Args{list: []string{"-c", "printf ready"}}, options, watch)
			require.NoError(t, err)
			defer c.stop()
			select {
			case <-c.ended():
			case <-time.After(10 * time.Second):
				t.Fatal("child did not exit")
			}
			require.NoError(t, r.SetReadDeadline(time.Now().Add(5*time.Second)))
			buf := make([]byte, 5)
			n, err := r.Read(buf)
			require.NoError(t, err)
			require.Equal(t, "ready", string(buf[:n]))
			if failure == "none" {
				require.NotNil(t, c.watchdog)
				pid := c.watchdog.Process.Pid
				require.Eventually(t, func() bool { return syscall.Kill(pid, 0) == syscall.ESRCH }, 5*time.Second, 10*time.Millisecond)
				require.Empty(t, logs.String())
				return
			}
			require.Nil(t, c.watchdog)
			var record map[string]any
			require.NoError(t, json.Unmarshal(logs.Bytes(), &record))
			require.Equal(t, "WARN", record["level"])
			require.Contains(t, record["msg"], "watchdog")
			if failure == "stdin" {
				require.Contains(t, record["error"], "Stdin already set")
			} else {
				require.Contains(t, record["error"], "missing-watchdog")
			}
		})
	}
}
