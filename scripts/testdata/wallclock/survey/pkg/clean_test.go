package pkg

// A T1 test that holds no socket, OS pipe or process (0095-MADR R39); the
// self-test plants one in its bubble.

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestCleanBubble(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan int)
		go func() { ch <- 1 }()
		<-ch
		time.Sleep(time.Millisecond)
	})
}
