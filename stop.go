package alns

import (
	"math/rand/v2"
)

type StoppingCriterion[S State] interface {
	IsDone(rnd *rand.Rand, best, current S) (bool, error)
}
