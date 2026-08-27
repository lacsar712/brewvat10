package brew

import (
	"errors"
	"strings"
	"testing"
)

// Scenario #795: three large vats in parallel; one fails. The batch must NOT
// report done, and the failure must surface in the returned error.
func TestFanoutMark_FailureIsNotDone(t *testing.T) {
	targets := []string{"vat-A", "vat-B", "vat-C"}
	boom := errors.New("vat-B CIP failed")

	fn := func(tgt string) error {
		if tgt == "vat-B" {
			return boom
		}
		return nil
	}

	done, err := FanoutMark(targets, fn)
	if done {
		t.Fatalf("done=true on incomplete fanout; batch would wrap up despite a failed vat")
	}
	if err == nil {
		t.Fatal("expected error from failed fanout, got nil")
	}
	if !strings.Contains(err.Error(), "fanout incomplete") {
		t.Fatalf("error should mention fanout incomplete, got: %v", err)
	}
	if !errors.Is(err, boom) {
		t.Fatalf("error should wrap the underlying vat failure, got: %v", err)
	}
}

func TestFanoutMark_AllSucceedIsDone(t *testing.T) {
	done, err := FanoutMark([]string{"a", "b", "c"}, func(string) error { return nil })
	if !done || err != nil {
		t.Fatalf("all targets ok: want done=true,nil err; got done=%v err=%v", done, err)
	}
}

func TestFanoutMark_EmptyIsDone(t *testing.T) {
	done, err := FanoutMark(nil, func(string) error { return nil })
	if !done || err != nil {
		t.Fatalf("no targets: want done=true,nil err; got done=%v err=%v", done, err)
	}
}
