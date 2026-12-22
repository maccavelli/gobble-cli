package subagent

import (
	"fmt"
	"sync"
	"testing"
)

// budgetRefused admits under a budget until the ended runs' roll-ups and the
// running runs' spend reach it, then refuses with R152's text, naming
// unpriced runs (A6).
func budgetRefused(t *testing.T) {
	const want = "Minion budget ($1.00) reached: this session's minions have cost $1.00. Do the task yourself."
	tr := newTestTree(t, TreeConfig{Budget: 1, Rolled: Spend{Cost: 0.6}})
	m1 := admitted(t, "A6", tr, Admission{ID: "m1", Depth: 1})
	setSpent(t, "A6", tr, m1, Spend{Cost: 0.3})
	admitted(t, "A6", tr, Admission{ID: "m2", Depth: 1}) // $0.90 of $1.00
	setSpent(t, "A6", tr, m1, Spend{Cost: 0.4})
	refusedWith(t, "A6", tr, Admission{ID: "m3", Depth: 1}, want)

	unpriced := newTestTree(t, TreeConfig{Budget: 1, Rolled: Spend{Cost: 0.6, Unpriced: 1}})
	u1 := admitted(t, "A6", unpriced, Admission{ID: "u1", Depth: 1})
	setSpent(t, "A6", unpriced, u1, Spend{Cost: 0.5, Unpriced: 1})
	refusedWith(t, "A6", unpriced, Admission{ID: "u2", Depth: 1},
		"Minion budget ($1.00) reached: this session's minions have cost $1.10, and 2 more ran on an unpriced model, not counted. Do the task yourself.")

	off := newTestTree(t, TreeConfig{Rolled: Spend{Cost: 50}})
	admitted(t, "A6", off, Admission{ID: "o1", Depth: 1}) // no budget: never refused
}

// budgetEndedCounted ends runs that spent: an ended run's spend stays in
// the budget beside the roll-ups read at open and the live runs' spend
// (A6's leg "ended run still counted", BR4).
func budgetEndedCounted(t *testing.T) {
	const over = "Minion budget ($1.00) reached: this session's minions have cost $1.50. Do the task yourself."
	tr := newTestTree(t, TreeConfig{Budget: 1})
	m1 := admitted(t, "A6", tr, Admission{ID: "m1", Depth: 1})
	setSpent(t, "A6", tr, m1, Spend{Cost: 1.5})
	refusedWith(t, "A6", tr, Admission{ID: "m2", Depth: 1}, over)
	endNode(t, "A6", tr, m1)
	refusedWith(t, "A6", tr, Admission{ID: "m3", Depth: 1}, over)

	sum := newTestTree(t, TreeConfig{Budget: 1, Rolled: Spend{Unpriced: 1}})
	e1 := admitted(t, "A6", sum, Admission{ID: "e1", Depth: 1})
	setSpent(t, "A6", sum, e1, Spend{Cost: 0.6, Unpriced: 1})
	endNode(t, "A6", sum, e1)
	l1 := admitted(t, "A6", sum, Admission{ID: "l1", Depth: 1}) // $0.60 of $1.00
	setSpent(t, "A6", sum, l1, Spend{Cost: 0.4})
	refusedWith(t, "A6", sum, Admission{ID: "l2", Depth: 1},
		"Minion budget ($1.00) reached: this session's minions have cost $1.00, and 2 more ran on an unpriced model, not counted. Do the task yourself.")
}

// budgetConcurrent reports spend from one goroutine while eight admit at
// once: the spend is read under Tree.mu (the race detector sees any read
// outside it), and once it reaches the budget every start is refused (H9).
func budgetConcurrent(t *testing.T) {
	tr := newTestTree(t, TreeConfig{Budget: 1, PerLevel: 1 << 20})
	payer := admitted(t, "H9", tr, Admission{ID: "payer", Depth: 1})
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		<-start
		for i := 1; i <= 100; i++ {
			if err := tr.SetSpent(payer, Spend{Cost: float64(i) / 100}); err != nil {
				t.Errorf("[H9] SetSpent: %v", err)
			}
		}
	})
	for k := range 8 {
		wg.Go(func() {
			<-start
			for j := range 50 {
				if g, err := tr.Admit(Admission{ID: fmt.Sprintf("k%d-%d", k, j), Depth: 1}); err == nil {
					g.Commit()
				}
			}
		})
	}
	close(start)
	wg.Wait()
	refusedWith(t, "H9", tr, Admission{ID: "late", Depth: 1},
		"Minion budget ($1.00) reached: this session's minions have cost $1.00. Do the task yourself.")
}
