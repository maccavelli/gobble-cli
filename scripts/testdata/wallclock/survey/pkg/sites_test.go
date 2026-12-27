package pkg

// A fixture for scripts/test_wallclock_survey.py: one wall-clock site of each
// class (0095-MADR F2), never built.

import (
	"net"
	"os/exec"
	"testing"
	"testing/synctest"
	"time"
)

func TestWindow(t *testing.T) {
	select {
	case <-make(chan int):
		t.Fatal("a notice came")
	case <-time.After(50 * time.Millisecond): // nothing within the window
	}
}

func TestTimer(t *testing.T) {
	start := time.Now()
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("took %v", d)
	}
}

func TestRisk(t *testing.T) {
	select {
	case <-make(chan int):
	case <-time.After(2 * time.Second):
		t.Fatal("no event")
	}
}

func TestSafe(t *testing.T) {
	select {
	case <-make(chan int):
	case <-time.After(30 * time.Second):
		t.Fatal("no event")
	}
}

func TestPoll(t *testing.T) {
	for !done() {
		time.Sleep(5 * time.Millisecond)
	}
}

func fakeServe() {
	time.Sleep(10 * time.Millisecond)
}

func TestData(t *testing.T) {
	exp := time.Now().Add(time.Hour)
	_ = exp
}

func removeBuildDir(window time.Duration) {
	deadline := time.Now().Add(window)
	_ = deadline
}

func TestBubble(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		time.Sleep(time.Second)
	})
}

func TestEnv(t *testing.T) {
	t.Setenv("FIXTURE_DELAY", "1500ms")
	_ = exec.Command("sh", "-c", "sleep 30")
}

func TestStray(t *testing.T) {
	time.Sleep(3 * time.Millisecond)
}

func TestTwice(t *testing.T) {
	select {
	case <-make(chan int):
	case <-time.After(5 * time.Second):
		t.Fatal("first")
	}
	select {
	case <-make(chan int):
		t.Fatal("second came")
	case <-time.After(5 * time.Second):
	}
}

func TestCompare(t *testing.T) {
	var took time.Duration
	if took > 100*time.Millisecond {
		t.Fatal("slow")
	}
}

func TestPlanned(t *testing.T) {
	l := listen(t)
	defer l.Close()
	if d := time.Since(time.Time{}); d < 0 {
		t.Fatal("never")
	}
}

func listen(t *testing.T) net.Listener {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func done() bool { return true }
