package alns

import (
	"math/rand/v2"
)

type AcceptanceCriterion[S State] interface {
	Accept(rnd *rand.Rand, best, current, candidate S) (bool, error)
}
