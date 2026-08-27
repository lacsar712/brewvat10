package brew

import "fmt"

func FanoutMark(targets []string, fn func(string) error) (done bool, err error) {
	if len(targets) == 0 {
		return true, nil
	}
	var first error
	for _, t := range targets {
		if e := fn(t); e != nil && first == nil {
			first = e
		}
	}
	if first != nil {
		// One or more fanout targets failed: the batch is NOT done.
		// Reporting done=true here would mask the failure in the batch
		// completion state, so callers wrap up despite an incomplete fanout.
		return false, fmt.Errorf("%s fanout incomplete: %w", "brewvat", first)
	}
	return true, nil
}
