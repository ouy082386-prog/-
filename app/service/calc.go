package service

import (
	"github.com/Knetic/govaluate"
)

func Calc(expr string) float64 {

	exp, err := govaluate.NewEvaluableExpression(expr)
	if err != nil {
		return 0
	}

	result, err := exp.Evaluate(nil)
	if err != nil {
		return 0
	}

	return result.(float64)
}