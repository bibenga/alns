package hillclimbing

import (
	"math/rand/v2"

	"github.com/bibenga/alns"
)

type HillClimbing[S alns.State] struct {
}

var _ alns.AcceptanceCriterion[alns.State] = &HillClimbing[alns.State]{}

func NewHillClimbing[S alns.State]() HillClimbing[S] {
	return HillClimbing[S]{}
}

func (a *HillClimbing[S]) Accept(rnd *rand.Rand, best, current, candidate S) (bool, error) {
	return candidate.Objective() <= current.Objective(), nil
}
