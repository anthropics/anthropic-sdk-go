//go:build unix && !linux

package secureprocess

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// processTable is one ps. Some ps read "pid=,ppid=" as one column with a heading, so each has its own -o.
func processTable() (all []proc) {
	ctx, cancel := context.WithTimeout(context.Background(), psWait)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/ps", "-A", "-o", "pid=", "-o", "ppid=", "-o", "lstart=")
	cmd.Env, cmd.Dir = []string{"LC_ALL=C", "TZ=UTC"}, "/"
	table, _ := cmd.Output()
	for _, line := range strings.Split(string(table), "\n") {
		if fields := strings.Fields(line); len(fields) > 2 {
			pid, _ := strconv.Atoi(fields[0])
			ppid, _ := strconv.Atoi(fields[1])
			all = append(all, proc{pid: pid, ppid: ppid, start: strings.Join(fields[2:], " ")})
		}
	}
	return all
}

func runs(p proc) bool { return send(p.pid, 0) }

const psWait = 500 * time.Millisecond // how long the listing may take where it needs a process of its own
