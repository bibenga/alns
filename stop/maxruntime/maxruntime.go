package maxruntime

import (
	"math/rand/v2"
	"time"

	"github.com/bibenga/alns"
)

type MaxRuntime[S alns.State] struct {
	MaxRuntime time.Duration
	started    time.Time
}

var _ alns.StoppingCriterion[alns.State] = &MaxRuntime[alns.State]{}

func NewMaxRuntime[S alns.State](maxRuntime time.Duration) *MaxRuntime[S] {
	return &MaxRuntime[S]{
		MaxRuntime: maxRuntime,
	}
}

func (s *MaxRuntime[S]) IsDone(rnd *rand.Rand, best, current S) (bool, error) {
	if s.started.IsZero() {
		s.started = time.Now()
		return false, nil
	}
	return time.Since(s.started) > s.MaxRuntime, nil
}
