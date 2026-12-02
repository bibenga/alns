package alns

import (
	"log/slog"
	"math/rand/v2"
	"slices"
	"time"
)

type Listener[S State] func(outcome Outcome, cand S) error

type ALNS[S State] struct {
	Logger            *slog.Logger
	Rnd               *rand.Rand
	CollectObjectives bool
	Listener          Listener[S]
	DestroyOperators  []Operator[S]
	RepairOperators   []Operator[S]
}

func NewAlns[S State](rnd *rand.Rand) *ALNS[S] {
	return &ALNS[S]{
		Logger:            nil,
		Rnd:               rnd,
		CollectObjectives: false,
		Listener:          nil,
		DestroyOperators:  nil,
		RepairOperators:   nil,
	}
}

func NewAlnsWithOperators[S State](rnd *rand.Rand, dOps, rOps []Operator[S]) *ALNS[S] {
	return &ALNS[S]{
		Logger:            nil,
		Rnd:               rnd,
		CollectObjectives: false,
		Listener:          nil,
		DestroyOperators:  slices.Clone(dOps),
		RepairOperators:   slices.Clone(rOps),
	}
}

func NewDefaultAlnsWithOperators[S State](dOps, rOps []Operator[S]) *ALNS[S] {
	return NewAlnsWithOperators(RuntimeRand, dOps, rOps)
}

func (a *ALNS[S]) AddDestroyOperator(ops ...Operator[S]) {
	a.DestroyOperators = append(a.DestroyOperators, ops...)
}

func (a *ALNS[S]) AddRepairOperators(ops ...Operator[S]) {
	a.DestroyOperators = append(a.RepairOperators, ops...)
}

// def iterate(initial_solution, select, accept, stop)
func (a *ALNS[S]) Iterate(
	initSol S,
	selectOp OperatorSelectionScheme[S],
	accept AcceptanceCriterion[S],
	stop StoppingCriterion[S],
) (*Result[S], error) {
	if len(a.DestroyOperators) == 0 || len(a.RepairOperators) == 0 {
		panic("Missing destroy or repair operators.")
	}

	curr := initSol
	best := initSol

	if a.Logger != nil {
		a.Logger.Info("Initial solution objective", "objective", initSol.Objective())
	}

	stats := newStatistics(len(a.DestroyOperators), len(a.RepairOperators))

	started := time.Now()
	if a.CollectObjectives {
		stats.collectObjective(0, initSol.Objective())
	}

	for {
		if done, err := stop.IsDone(a.Rnd, best, curr); err != nil {
			return nil, err
		} else if done {
			break
		}

		dIdx, rIdx, err := selectOp.Select(a.Rnd, best, curr)
		if err != nil {
			return nil, err
		}
		if a.Logger != nil {
			a.Logger.Debug("Selected operators", "destroy", dIdx, "repair", rIdx)
		}
		destroyOp := a.DestroyOperators[dIdx]
		repairOp := a.RepairOperators[rIdx]

		destroyed, err := destroyOp(curr, a.Rnd)
		if err != nil {
			return nil, err
		}
		cand, err := repairOp(destroyed, a.Rnd)
		if err != nil {
			return nil, err
		}

		var outcome Outcome
		best, curr, outcome, err = a.evalCand(accept, best, curr, cand)
		if err != nil {
			return nil, err
		}

		err = selectOp.Update(cand, dIdx, rIdx, outcome)
		if err != nil {
			return nil, err
		}

		stats.IterationCount++
		if a.CollectObjectives {
			stats.collectObjective(time.Since(started), curr.Objective())
		}
		stats.collectOperators(dIdx, rIdx, outcome)
	}
	stats.TotalRuntime = time.Since(started)

	if a.Logger != nil {
		a.Logger.Info("Finished iterating",
			"duration", stats.TotalRuntime,
			"best", best.Objective())
	}

	result := Result[S]{
		Best:       best,
		Statistics: stats,
	}
	return &result, nil
}

func (a *ALNS[S]) evalCand(accept AcceptanceCriterion[S], best, curr, cand S) (S, S, Outcome, error) {
	outcome, err := a.determineOutcome(accept, best, curr, cand)
	if err != nil {
		var zero S
		return zero, zero, Reject, err
	}

	if a.Listener != nil {
		if err := a.Listener(outcome, cand); err != nil {
			var zero S
			return zero, zero, Reject, err
		}
	}

	switch outcome {
	case Best:
		return cand, cand, outcome, nil
	case Reject:
		return best, curr, outcome, nil
	default:
		return best, cand, outcome, nil
	}
}

func (a *ALNS[S]) determineOutcome(accept AcceptanceCriterion[S], best, curr, cand S) (Outcome, error) {
	outcome := Reject

	if accepted, err := accept.Accept(a.Rnd, best, curr, cand); err != nil {
		return 0, err
	} else if accepted {
		// accept candidate
		outcome = Accept

		if cand.Objective() < curr.Objective() {
			outcome = Better
		}
	}

	if cand.Objective() < best.Objective() {
		// candidate is new best
		outcome = Best
		if a.Logger != nil {
			a.Logger.Info("New best solution", "objective", cand.Objective())
		}
	}

	return outcome, nil
}
