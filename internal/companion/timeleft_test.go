package companion

import (
	"testing"
	"time"
)

func TestTimeLeft(t *testing.T) {
	for _, c := range []struct {
		elapsed         time.Duration
		finished, total int
		want            string
	}{
		{10 * time.Second, 2, 58, ""},
		{8 * time.Minute, 39, 58, ", about 4 minutes left"},
		{time.Minute, 30, 40, ", under a minute left"},
		{time.Minute, 10, 20, ", about 1 minute left"},
		{time.Minute, 58, 58, ""},
	} {
		if got := timeLeft(c.elapsed, c.finished, c.total); got != c.want {
			t.Errorf("timeLeft(%v, %d, %d) = %q, want %q", c.elapsed, c.finished, c.total, got, c.want)
		}
	}
}
