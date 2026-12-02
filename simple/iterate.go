package simple

import (
	"github.com/bibenga/alns"
	"github.com/bibenga/alns/accept/hillclimbing"
	"github.com/bibenga/alns/select/roulettewheel"
	"github.com/bibenga/alns/stop/maxiterations"
)

func Iterate[S alns.State](
	initial S,
	destroyOperators []alns.Operator[S],
	repairOperators []alns.Operator[S],
	scores [4]float64, // scores for RouletteWheel
	decay float64, // decay for RouletteWheel
	maxIterations int, // maxIterations for MaxIterations
) (*alns.Result[S], error) {
	selector, err := roulettewheel.NewRouletteWheel[S](
		scores,
		decay,
		len(destroyOperators),
		len(repairOperators),
		nil,
	)
	if err != nil {
		return nil, err
	}
	acceptor := hillclimbing.NewHillClimbing[S]()
	stop := maxiterations.NewMaxIterations[S](maxIterations)
	solver := alns.NewDefaultAlnsWithOperators[S](destroyOperators, repairOperators)
	return solver.Iterate(initial, selector, acceptor, stop)
}
