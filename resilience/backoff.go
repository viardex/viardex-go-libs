// Package resilience provides exponential backoff, retry loops, and circuit breaker wrappers.
package resilience

import (
	"math/rand"
	"net/http"
	"time"
)

func fullJitterBackoff(minWait, maxWait time.Duration, attempt int, _ *http.Response) time.Duration {
	if minWait <= 0 {
		minWait = 200 * time.Millisecond
	}
	if maxWait < minWait {
		maxWait = minWait
	}
	capWait := minWait
	for i := 0; i < attempt && capWait < maxWait; i++ {
		if capWait > maxWait/2 {
			capWait = maxWait
			break
		}
		capWait *= 2
	}
	return time.Duration(rand.Int63n(int64(capWait) + 1))
}
