package alns

type Result[S State] struct {
	Best       S
	Statistics *Statistics
}
