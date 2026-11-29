package alns

import (
	"math/rand/v2"
)

type OperatorSelectionScheme[S State] interface {
	Select(rnd *rand.Rand, best, current S) (deleteOpIndx, repairOpIndx int, err error)
	Update(candidate S, deleteOpIndx, repairOpIndx int, outcome Outcome) error
}
