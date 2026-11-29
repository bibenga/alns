# ALNS in Go 

This is a **partial port/adaptation** of the Python library [N-Wouda/ALNS](https://github.com/N-Wouda/ALNS) to the **Go** programming language.  

The original implementation can be found here: [N-Wouda/ALNS](https://github.com/N-Wouda/ALNS).

## Overview
- Implements core components of the ALNS metaheuristic: **destroy operators**, **repair operators**, **acceptance criteria**, and the **operator selection mechanism**.
- Can be used to solve complex combinatorial optimization problems such as TSP, VRP, and others, similar to the Python version.


## Import the module in your Go project:
```go
import "github.com/bibenga/alns"
```

## Exmaple
```go

type ProblemState struct {
}

func (s *ProblemState) Objective() float64 {
}

...
func main() {
    initSol := NewMyProblemState(...)

    destroyOperators := []alns.Operator[*ProblemState]{destroyOperator1, destroyOperator2}
    repairOperators := []alns.Operator[*ProblemState]{repairOperator1, repairOperator2}

    selector, err := alns.NewRouletteWhee[*ProblemState](
        [4]float64{3, 2, 1, 0.5},
        0.8,
        len(destroyOperators),
        len(repairOperators),
        nil,
    )
    if err != nil {
        ...
    }

    acceptor := hillclimbing.NewHillClimbing[*ProblemState]()

    stop := maxiterations.NewMaxIterations[*ProblemState](2000)

    solver := NewAlns[*ProblemState](rnd, destroyOperators, repairOperators)
    if result, err := solver.Iterate(initSol, sel, accept, stop); err != nil {
        ...
    } else {
        // do something with result
    }
}
```