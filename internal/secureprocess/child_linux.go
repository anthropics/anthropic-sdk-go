package secureprocess

import (
	"os"
	"strconv"
	"strings"
)

func readProc(pid int) (proc, bool) {
	stat, _ := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	// The name, in brackets, can hold anything. After the last bracket come the state, the parent, the group and the
	// session. The start time is the 20th.
	fields := strings.Fields(string(stat[strings.LastIndexByte(string(stat), ')')+1:]))
	if len(fields) < 20 {
		return proc{}, false // it is gone
	}
	ppid, _ := strconv.Atoi(fields[1])
	session, _ := strconv.Atoi(fields[3])
	return proc{pid, ppid, session, fields[19], fields[0] == "Z" || fields[0] == "X"}, true
}

// processTable starts no process and does not wait.
func processTable() (all []proc) {
	// A /proc that was mounted for another pid namespace has other numbers for the same processes, so a signal would
	// go to a stranger.
	if self, _ := os.Readlink("/proc/self"); self != strconv.Itoa(os.Getpid()) {
		return nil
	}
	entries, _ := os.ReadDir("/proc")
	for _, entry := range entries {
		if pid, err := strconv.Atoi(entry.Name()); err == nil {
			if p, ok := readProc(pid); ok {
				all = append(all, p)
			}
		}
	}
	return all
}

// A process that has ended answers to signal 0 until it is reaped, and in a container nobody may ever reap it.
// So Linux looks at the state.
func runs(p proc) bool {
	now, ok := readProc(p.pid)
	return ok && now.start == p.start && !now.over
}
