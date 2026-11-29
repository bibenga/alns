package multi

import (
	"math/rand/v2"

	"github.com/bibenga/alns"
)

type MultipleStoppingCriterions[S alns.State] []alns.StoppingCriterion[S]

var _ alns.StoppingCriterion[alns.State] = MultipleStoppingCriterions[alns.State]{}

func NewMultipleStoppingCriterions[S alns.State](criterions ...alns.StoppingCriterion[S]) MultipleStoppingCriterions[S] {
	if len(criterions) == 0 {
		panic("no criterias were specified")
	}
	return criterions
}

func (s MultipleStoppingCriterions[S]) IsDone(rnd *rand.Rand, best, current S) (bool, error) {
	if len(s) == 0 {
		panic("no criterias were specified")
	}
	for _, c := range s {
		if done, err := c.IsDone(rnd, best, current); err != nil {
			return true, err
		} else if done {
			return true, nil
		}
	}
	return false, nil
}
