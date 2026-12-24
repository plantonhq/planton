package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// syncBuffer is a writer a waiting take and the test can share.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func testShare(t *testing.T, pid int, free uint64) (*machineShare, *syncBuffer) {
	t.Helper()
	out := &syncBuffer{}
	return &machineShare{
		dir:        filepath.Join(t.TempDir(), "planton-heavy"),
		slots:      3,
		diskPath:   "/",
		floorBytes: 40e9,
		owner:      "test-session",
		what:       "e2eprove --provider aws --kinds 2 kinds",
		pid:        pid,
		poll:       5 * time.Millisecond,
		report:     20 * time.Millisecond,
		staleAfter: time.Minute,
		out:        out,
		freeBytes:  func(string) (uint64, error) { return free, nil },
		alive:      func(int) bool { return true },
		ancestors:  func() []int { return nil },
	}, out
}

func TestTwoRunsShareThreeSlotsAndAFourthWaits(t *testing.T) {
	m, out := testShare(t, 101, 100e9)
	first, err := m.take()
	if err != nil || first == nil {
		t.Fatalf("first take: %v", err)
	}
	second, err := m.take()
	if err != nil || second == nil || second.path == first.path {
		t.Fatalf("second take must get its own slot: %v", err)
	}
	owner := readOwner(filepath.Join(first.path, "owner"))
	if owner["owner"] != "test-session" || owner["pid"] != "101" || owner["what"] != m.what {
		t.Fatalf("owner file: %v", owner)
	}
	if _, err := time.ParseInLocation(ownerTimeLayout, owner["started"], time.Local); err != nil {
		t.Fatalf("started: %v", err)
	}
	third, _ := m.take()

	done := make(chan *heldSlot)
	go func() {
		s, _ := m.take()
		done <- s
	}()
	select {
	case <-done:
		t.Fatal("a fourth run must wait while all three slots are held")
	case <-time.After(100 * time.Millisecond):
	}
	if !strings.Contains(out.String(), "every heavy-work slot is busy") || !strings.Contains(out.String(), "test-session (pid 101") {
		t.Fatalf("a waiting run names who holds the slots:\n%s", out.String())
	}
	second.release()
	select {
	case fourth := <-done:
		if fourth == nil || fourth.path != second.path {
			t.Fatalf("the fourth run takes the slot given back, got %+v", fourth)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the fourth run never took the freed slot")
	}
	first.release()
	third.release()
	if _, err := os.Stat(first.path); !os.IsNotExist(err) {
		t.Fatal("release removes the slot directory")
	}
}

func TestASlotWhoseOwnerDiedIsClearedAndTaken(t *testing.T) {
	m, out := testShare(t, 202, 100e9)
	m.slots = 1
	m.alive = func(pid int) bool { return pid != 999 }
	stale := filepath.Join(m.dir, "slot-1")
	if err := os.MkdirAll(stale, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stale, "owner"), []byte("owner: gone\nwhat: x\npid: 999\nstarted: 2026-01-01T00:00:00\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	slot, err := m.take()
	if err != nil || slot == nil {
		t.Fatalf("take: %v", err)
	}
	if readOwner(filepath.Join(slot.path, "owner"))["pid"] != "202" {
		t.Fatal("the stale slot must now be this run's")
	}
	if !strings.Contains(out.String(), "cleared stale slot-1") {
		t.Fatalf("clearing a stale slot is said:\n%s", out.String())
	}
}

func TestAFreshSlotWithoutAnOwnerFileIsNotStale(t *testing.T) {
	m, _ := testShare(t, 303, 100e9)
	if err := os.MkdirAll(filepath.Join(m.dir, "slot-1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, stale := m.inspect(filepath.Join(m.dir, "slot-1")); stale {
		t.Fatal("a slot just made, owner not yet written, belongs to whoever made it")
	}
}

func TestARunWaitsWhileTheDiskIsUnderTheFloor(t *testing.T) {
	m, out := testShare(t, 404, 10e9)
	var mu sync.Mutex
	free := uint64(10e9)
	m.freeBytes = func(string) (uint64, error) {
		mu.Lock()
		defer mu.Unlock()
		return free, nil
	}
	done := make(chan *heldSlot)
	go func() {
		s, _ := m.take()
		done <- s
	}()
	select {
	case <-done:
		t.Fatal("a run must not start under the disk floor")
	case <-time.After(100 * time.Millisecond):
	}
	if !strings.Contains(out.String(), "under the 40 GB floor") {
		t.Fatalf("a waiting run says why:\n%s", out.String())
	}
	mu.Lock()
	free = 100e9
	mu.Unlock()
	select {
	case s := <-done:
		if s == nil {
			t.Fatal("no slot taken once the disk freed up")
		}
		s.release()
	case <-time.After(2 * time.Second):
		t.Fatal("the run never started once the disk freed up")
	}
}

func TestARunUnderAParentThatHoldsASlotTakesNoOther(t *testing.T) {
	m, _ := testShare(t, 505, 100e9)
	parent, err := m.take()
	if err != nil {
		t.Fatal(err)
	}
	child := *m
	child.pid = 506
	child.ancestors = func() []int { return []int{505} }
	slot, err := child.take()
	if err != nil || slot != nil {
		t.Fatalf("the child runs under its parent's slot, got %+v, %v", slot, err)
	}
	parent.release()
}

func TestWaitingRunsTakeFreedSlotsInTheOrderTheyArrived(t *testing.T) {
	m, _ := testShare(t, 201, 100e9)
	m.slots = 1
	held, err := m.take()
	if err != nil || held == nil {
		t.Fatalf("first take: %v", err)
	}
	order := make(chan string, 2)
	older := *m
	older.what = "older"
	go func() {
		s, _ := older.take()
		order <- "older"
		time.Sleep(50 * time.Millisecond)
		s.release()
	}()
	time.Sleep(30 * time.Millisecond)
	newer := *m
	newer.what = "newer"
	go func() {
		s, _ := newer.take()
		order <- "newer"
		s.release()
	}()
	time.Sleep(30 * time.Millisecond)
	held.release()
	if first := <-order; first != "older" {
		t.Fatalf("the run that waited longer must take the freed slot first, got %s", first)
	}
	if second := <-order; second != "newer" {
		t.Fatalf("got %s", second)
	}
}

func TestATicketOfARunThatIsGoneHoldsNoOneBack(t *testing.T) {
	m, _ := testShare(t, 301, 100e9)
	m.alive = func(pid int) bool { return pid != 999 }
	if err := os.MkdirAll(filepath.Join(m.dir, "queue"), 0o755); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(m.dir, "queue", "00000000000000000001-999")
	if err := os.WriteFile(stale, []byte("pid: 999\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := m.take()
	if err != nil || s == nil {
		t.Fatalf("a dead run's ticket must not block: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatal("the dead run's ticket is removed")
	}
	s.release()
}

func TestAFreeSlotWaitsWhileTheMachineIsOverloaded(t *testing.T) {
	m, out := testShare(t, 101, 100e9)
	var calls atomic.Int32
	m.loadLimit = 24
	m.load = func() (float64, error) {
		if calls.Add(1) < 3 {
			return 31, nil
		}
		return 12, nil
	}
	slot, err := m.take()
	if err != nil || slot == nil {
		t.Fatalf("take: %v %v", slot, err)
	}
	defer slot.release()
	if calls.Load() < 3 || !strings.Contains(out.String(), "above 24.0 (PLANTON_LOAD_LIMIT)") {
		t.Fatalf("calls %d, out %q", calls.Load(), out.String())
	}
}
