package mcpclient

import (
	"os"
	"runtime"
	"time"

	"golang.org/x/sys/unix"
)

// Set before any init function runs, so the fixture's init, which runs the
// holder, finds it.
var _ = func() bool {
	exitMainThread = mainThreadExit
	return true
}()

// mainThreadExit ends the holder's main thread alone with exit(2), not
// exit_group(2), while a goroutine locked to a thread of its own runs on
// (0087-MADR R94). That goroutine calls ready once the process's stat reads
// Z with two threads or more, then sleeps. The runtime keeps one P for the
// main thread it no longer has, so the holder asks for more.
func mainThreadExit(ready func()) {
	runtime.LockOSThread() // init's goroutine stays on the main thread, which ends below
	runtime.GOMAXPROCS(4)
	go func() {
		runtime.LockOSThread()
		for i := 0; ; i++ {
			if st, n, err := procState(os.Getpid()); err == nil && st == 'Z' && n >= 2 {
				ready()
				break
			}
			if i == 30000 {
				os.Exit(7)
			}
			time.Sleep(time.Millisecond)
		}
		for {
			time.Sleep(time.Hour)
		}
	}()
	_, _, _ = unix.RawSyscall(unix.SYS_EXIT, 0, 0, 0) //nolint:errcheck // exit(2): this thread alone; it does not return
}
