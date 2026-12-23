package builtin

import (
	"errors"
	"testing"
)

// K6b-f: a spill keeps the first error writing its file, the one the model
// is told and the run's report is told; a later error, as the next attempt
// to open the file, is dropped, where the code before 0092 kept the last
// (0092-PLAN P3, pass 2; 0092-MADR K6b-f).
func TestSpillKeepsFirstError(t *testing.T) {
	first, second := errors.New("first"), errors.New("second")
	var reported []error
	s := &spill{report: func(err error) { reported = append(reported, err) }}
	s.fail(first)
	s.fail(second)
	if !errors.Is(s.err, first) || errors.Is(s.err, second) {
		t.Errorf("FAIL keep: the spill's error is %v, want the first, %v", s.err, first)
	}
	if len(reported) != 1 || !errors.Is(reported[0], first) {
		t.Errorf("FAIL report: reported %v, want the first error alone", reported)
	}
}
