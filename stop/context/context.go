package context

import (
	"context"
	"math/rand/v2"

	"github.com/bibenga/alns"
)

type Context[S alns.State] struct {
	Context context.Context
}

var _ alns.StoppingCriterion[alns.State] = &Context[alns.State]{}

func NewContext[S alns.State](context context.Context) *Context[S] {
	return &Context[S]{
		Context: context,
	}
}

func (s *Context[S]) IsDone(rnd *rand.Rand, best, current S) (bool, error) {
	select {
	case <-s.Context.Done():
		return true, nil
	default:
		return false, nil
	}
}
