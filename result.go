package alns

type Result[S State] struct {
	BestState  S
	Statistics Statistics
}
