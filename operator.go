package alns

import "math/rand/v2"

type Operator[S State] func(state S, rnd *rand.Rand) (S, error)
