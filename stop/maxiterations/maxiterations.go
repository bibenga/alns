package maxiterations

import (
	"math/rand/v2"

	"github.com/bibenga/alns"
)

type MaxIterations[S alns.State] struct {
	MaxIterations    int
	currentIteration int
}

var _ alns.StoppingCriterion[alns.State] = &MaxIterations[alns.State]{}

func NewMaxIterations[S alns.State](maxIterations int) *MaxIterations[S] {
	return &MaxIterations[S]{
		MaxIterations: maxIterations,
	}
}

func (s *MaxIterations[S]) IsDone(rnd *rand.Rand, best, current S) (bool, error) {
	s.currentIteration++
	return s.currentIteration > s.MaxIterations, nil
}
