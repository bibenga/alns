package maxruntime

import (
	"testing"
	"time"

	"github.com/bibenga/alns/internal/testutil"
)

func TestMaxRuntime(t *testing.T) {
	stop := MaxRuntime[*testutil.FakeState]{
		MaxRuntime: 100 * time.Millisecond,
	}

	started := time.Now()
	for {
		if done, err := stop.IsDone(nil, nil, nil); err != nil {
			t.Fatal(err)
		} else if done {
			break
		}
		time.Sleep(1 * time.Millisecond)
	}
	elapsed := time.Since(started).Milliseconds()
	if !(100 <= elapsed && elapsed <= 105) {
		t.Fatalf("expected duration 100ms, actual %d", elapsed)
	}
}
