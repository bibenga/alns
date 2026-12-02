package alns

type Listener[S State] func(outcome Outcome, cand S) error
