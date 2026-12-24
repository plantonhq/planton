package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Heavy work on this machine (a prove run, a kind cluster, a long build)
// takes one of a few slot directories under ~/.cache/planton-heavy first, so
// sessions sharing the laptop never pile on together. Hand-run work and this
// tool use the same slots and the same owner file.

const (
	defaultHeavySlots  = 5
	defaultDiskFloorGB = 40
	// ownerTimeLayout is how the owner file's started line is written.
	ownerTimeLayout = "2006-01-02T15:04:05"
)

// machineShare is how a run waits its turn on the machine.
type machineShare struct {
	dir   string // holds slot-1 .. slot-N
	slots int
	// diskPath is on the filesystem whose free space is checked.
	diskPath   string
	floorBytes uint64
	owner      string
	what       string
	pid        int
	poll       time.Duration // how often a waiting run looks again
	report     time.Duration // how often a waiting run says why
	staleAfter time.Duration // an unreadable owner older than this is stale
	out        io.Writer
	freeBytes  func(path string) (uint64, error)
	alive      func(pid int) bool
	ancestors  func() []int
	// loadLimit is the one-minute load average above which a free slot is
	// not taken yet; load reads it. Zero or a nil load leaves it unchecked.
	loadLimit float64
	load      func() (float64, error)
}

// heldSlot is a slot this process took; release is safe to call more than
// once and from any goroutine.
type heldSlot struct {
	path string
	pid  int
	once sync.Once
}

// newMachineShare reads the machine's settings from the environment.
func newMachineShare(diskPath, what string) (*machineShare, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	slots := defaultHeavySlots
	if v := os.Getenv("PLANTON_HEAVY_SLOTS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return nil, fmt.Errorf("PLANTON_HEAVY_SLOTS=%q is not a positive count", v)
		}
		slots = n
	}
	floorGB := float64(defaultDiskFloorGB)
	if v := os.Getenv("PLANTON_DISK_FLOOR_GB"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0 {
			return nil, fmt.Errorf("PLANTON_DISK_FLOOR_GB=%q is not a size in GB", v)
		}
		floorGB = f
	}
	// Five slots let cloud-bound runs (which mostly wait on a provider's
	// API) share the machine; the load gate keeps local-heavy work (kind
	// lanes, Bazel, Java) from piling onto a saturated CPU.
	loadLimit := 1.5 * float64(runtime.NumCPU())
	if v := os.Getenv("PLANTON_LOAD_LIMIT"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0 {
			return nil, fmt.Errorf("PLANTON_LOAD_LIMIT=%q is not a load average", v)
		}
		loadLimit = f
	}
	owner := os.Getenv("PLANTON_SESSION_NAME")
	if owner == "" {
		owner = "e2eprove"
	}
	return &machineShare{
		dir:        filepath.Join(home, ".cache", "planton-heavy"),
		slots:      slots,
		diskPath:   diskPath,
		floorBytes: uint64(floorGB * 1e9),
		owner:      owner,
		what:       what,
		pid:        os.Getpid(),
		poll:       15 * time.Second,
		report:     5 * time.Minute,
		staleAfter: 10 * time.Minute,
		out:        os.Stdout,
		freeBytes:  diskFree,
		alive:      pidAlive,
		ancestors:  processAncestors,
		loadLimit:  loadLimit,
		load:       loadAverage,
	}, nil
}

// take waits until the disk is above the floor and a slot is free, then
// holds it. It returns nil, nil when a process this one runs under already
// holds a slot (a driver that took one for the batches it runs): the work is
// counted once.
func (m *machineShare) take() (*heldSlot, error) {
	if err := os.MkdirAll(m.dir, 0o755); err != nil {
		return nil, err
	}
	if holder := m.heldByAncestor(); holder != "" {
		fmt.Fprintf(m.out, "running under %s, which a parent process holds\n", holder)
		return nil, nil
	}
	// Waiting runs take slots in the order they arrived: each holds a
	// ticket, and only the oldest live ticket tries for a free slot.
	ticket, err := m.enqueue()
	if err != nil {
		return nil, err
	}
	defer os.Remove(ticket)
	var lastDisk, lastSlots, lastQueue time.Time
	for {
		free, err := m.freeBytes(m.diskPath)
		if err != nil {
			return nil, fmt.Errorf("reading free disk space: %w", err)
		}
		if free < m.floorBytes {
			if time.Since(lastDisk) >= m.report {
				fmt.Fprintf(m.out, "waiting: %.0f GB free on the disk holding %s, under the %.0f GB floor (PLANTON_DISK_FLOOR_GB)\n", float64(free)/1e9, m.diskPath, float64(m.floorBytes)/1e9)
				lastDisk = time.Now()
			}
			time.Sleep(m.poll)
			continue
		}
		if ahead := m.ahead(ticket); ahead > 0 {
			if time.Since(lastQueue) >= m.report {
				fmt.Fprintf(m.out, "waiting: %d run(s) queued before this one for a heavy-work slot\n", ahead)
				lastQueue = time.Now()
			}
			time.Sleep(m.poll)
			continue
		}
		if m.load != nil && m.loadLimit > 0 {
			if load, err := m.load(); err == nil && load > m.loadLimit {
				if time.Since(lastSlots) >= m.report {
					fmt.Fprintf(m.out, "waiting: the machine's load is %.1f, above %.1f (PLANTON_LOAD_LIMIT)\n", load, m.loadLimit)
					lastSlots = time.Now()
				}
				time.Sleep(m.poll)
				continue
			}
		}
		slot, holders, err := m.tryTake()
		if err != nil {
			return nil, err
		}
		if slot != nil {
			fmt.Fprintf(m.out, "holding %s for this run\n", slot.path)
			return slot, nil
		}
		if time.Since(lastSlots) >= m.report {
			fmt.Fprintf(m.out, "waiting: every heavy-work slot is busy: %s\n", strings.Join(holders, "; "))
			lastSlots = time.Now()
		}
		time.Sleep(m.poll)
	}
}

// enqueue writes this run's ticket: a file named by its arrival time and
// pid in the queue folder beside the slots.
func (m *machineShare) enqueue() (string, error) {
	dir := filepath.Join(m.dir, "queue")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("%020d-%d", time.Now().UnixNano(), m.pid))
	body := fmt.Sprintf("owner: %s\nwhat: %s\npid: %d\n", m.owner, m.what, m.pid)
	return path, os.WriteFile(path, []byte(body), 0o644)
}

// ahead counts the live tickets older than this one, removing tickets whose
// run is gone.
func (m *machineShare) ahead(ticket string) int {
	entries, err := os.ReadDir(filepath.Dir(ticket))
	if err != nil {
		return 0
	}
	mine := filepath.Base(ticket)
	count := 0
	for _, e := range entries {
		name := e.Name()
		if name >= mine {
			continue
		}
		dash := strings.LastIndex(name, "-")
		pid, err := strconv.Atoi(name[dash+1:])
		if dash < 0 || err != nil || !m.alive(pid) {
			os.Remove(filepath.Join(filepath.Dir(ticket), name))
			continue
		}
		count++
	}
	return count
}

// tryTake takes the first free slot, clearing stale ones on the way, or
// returns who holds each slot.
func (m *machineShare) tryTake() (*heldSlot, []string, error) {
	var holders []string
	for i := 1; i <= m.slots; i++ {
		path := filepath.Join(m.dir, fmt.Sprintf("slot-%d", i))
		err := os.Mkdir(path, 0o755)
		if errors.Is(err, os.ErrExist) {
			owner, stale := m.inspect(path)
			if !stale {
				holders = append(holders, filepath.Base(path)+": "+owner)
				continue
			}
			if !m.clearStale(path, owner) {
				holders = append(holders, filepath.Base(path)+": "+owner)
				continue
			}
			err = os.Mkdir(path, 0o755)
			if errors.Is(err, os.ErrExist) {
				// Another process took it first.
				holders = append(holders, filepath.Base(path)+": just taken")
				continue
			}
		}
		if err != nil {
			return nil, nil, err
		}
		body := fmt.Sprintf("owner: %s\nwhat: %s\npid: %d\nstarted: %s\n", m.owner, m.what, m.pid, time.Now().Format(ownerTimeLayout))
		if err := os.WriteFile(filepath.Join(path, "owner"), []byte(body), 0o644); err != nil {
			os.RemoveAll(path)
			return nil, nil, err
		}
		return &heldSlot{path: path, pid: m.pid}, nil, nil
	}
	return nil, holders, nil
}

// inspect says who holds a slot and whether the hold is stale: its owner pid
// no longer runs, or its owner file cannot be read and is older than
// staleAfter.
func (m *machineShare) inspect(path string) (string, bool) {
	fields := readOwner(filepath.Join(path, "owner"))
	pid, err := strconv.Atoi(fields["pid"])
	if fields == nil || err != nil || pid <= 0 {
		info, statErr := os.Stat(path)
		old := statErr == nil && time.Since(info.ModTime()) > m.staleAfter
		return "owner file unreadable", old
	}
	desc := fmt.Sprintf("%s (pid %d, since %s): %s", fields["owner"], pid, fields["started"], fields["what"])
	return desc, !m.alive(pid)
}

// clearStale removes a stale slot after looking once more that it is the
// same hold, and says so.
func (m *machineShare) clearStale(path, owner string) bool {
	if again, stale := m.inspect(path); !stale || again != owner {
		return false
	}
	if err := os.RemoveAll(path); err != nil {
		return false
	}
	fmt.Fprintf(m.out, "cleared stale %s (%s)\n", filepath.Base(path), owner)
	return true
}

// heldByAncestor names the slot a parent process of this one holds, or "".
func (m *machineShare) heldByAncestor() string {
	parents := map[int]bool{}
	for _, pid := range m.ancestors() {
		parents[pid] = true
	}
	for i := 1; i <= m.slots; i++ {
		path := filepath.Join(m.dir, fmt.Sprintf("slot-%d", i))
		if pid, err := strconv.Atoi(readOwner(filepath.Join(path, "owner"))["pid"]); err == nil && parents[pid] {
			return path
		}
	}
	return ""
}

// release gives the slot back: the owner file, then the directory. A slot
// whose owner file no longer names this process is left alone.
func (h *heldSlot) release() {
	if h == nil {
		return
	}
	h.once.Do(func() {
		owner := filepath.Join(h.path, "owner")
		if readOwner(owner)["pid"] != strconv.Itoa(h.pid) {
			return
		}
		os.Remove(owner)
		os.Remove(h.path)
	})
}

// readOwner parses an owner file's "key: value" lines; nil when unreadable.
func readOwner(path string) map[string]string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	fields := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok {
			fields[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return fields
}

func pidAlive(pid int) bool {
	return !errors.Is(syscall.Kill(pid, 0), syscall.ESRCH)
}

func diskFree(path string) (uint64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, err
	}
	return uint64(st.Bavail) * uint64(st.Bsize), nil
}

// processAncestors is this process's parent, its parent, and so on.
func processAncestors() []int {
	var out []int
	for pid := os.Getppid(); pid > 1 && len(out) < 64; {
		out = append(out, pid)
		raw, err := exec.Command("ps", "-o", "ppid=", "-p", strconv.Itoa(pid)).Output()
		if err != nil {
			break
		}
		next, err := strconv.Atoi(strings.TrimSpace(string(raw)))
		if err != nil || next == pid {
			break
		}
		pid = next
	}
	return out
}

// loadAverage is the machine's one-minute load average.
func loadAverage() (float64, error) {
	out, err := exec.Command("sysctl", "-n", "vm.loadavg").Output()
	if err != nil {
		return 0, err
	}
	fields := strings.Fields(strings.Trim(strings.TrimSpace(string(out)), "{}"))
	if len(fields) == 0 {
		return 0, fmt.Errorf("unreadable load average %q", out)
	}
	return strconv.ParseFloat(fields[0], 64)
}
