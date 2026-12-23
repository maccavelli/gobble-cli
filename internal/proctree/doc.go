// Package proctree runs a command as a tree that can be stopped whole: its
// own process group on Unix, a kill-on-close Job object on Windows. mcpclient
// stops stdio servers with it, and the shell tools stop commands with it.
//
// On Unix a tree Watch returns ends through one ladder at every end, a
// cancel, a timeout or the leader's own exit (0087-MADR R7): SIGTERM and
// SIGCONT to the group, a grace while live members remain, SIGKILL to the
// group, and only then the reap. A member is live until every one of its
// threads has exited (0087-MADR R93). On Windows the job is frozen, its
// members are listed and opened, the job is terminated, and End waits on
// each member up to WaitDelay (R97). The clock, the recording hook and the
// system calls are test seams.
// Stability: internal
package proctree
