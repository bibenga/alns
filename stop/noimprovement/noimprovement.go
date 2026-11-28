package noimprovement

import (
	"math/rand/v2"

	"github.com/bibenga/alns"
)

type NoImprovement[S alns.State] struct {
	MaxIterations int
	counter       int
	isInitialized bool
	target        float64
}

var _ alns.StoppingCriterion[alns.State] = &NoImprovement[alns.State]{}

func NewNoImprovement[S alns.State](maxIterations int) *NoImprovement[S] {
	return &NoImprovement[S]{
		MaxIterations: maxIterations,
	}
}

func (s *NoImprovement[S]) IsDone(rnd *rand.Rand, best, current S) (bool, error) {
	if !s.isInitialized || best.Objective() < s.target {
		s.isInitialized = true
		s.target = best.Objective()
		s.counter = 0
	} else {
		s.counter++
	}
	return s.counter >= s.MaxIterations, nil
}
