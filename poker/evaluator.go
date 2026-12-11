package poker

import "fmt"

// HandEvaluator is the common interface of both variants. It evaluates the
// best 5-card hand that can be formed from 5 to 7 cards (Texas Hold'em: two
// hole cards plus up to five community cards).
type HandEvaluator interface {
	// Name identifies the variant.
	Name() string
	// Evaluate returns the score of the best 5-card hand, or InvalidScore if
	// fewer than 5 or more than 7 cards or duplicate cards are given.
	Evaluate(cards []Card) Score
}

// Variant names used by the API.
const (
	VariantArray2D = "2d"
	VariantNoArray = "no2d"
)

// EvaluatorByName returns the evaluator for a variant name ("" = default).
func EvaluatorByName(name string) (HandEvaluator, error) {
	switch name {
	case "", VariantArray2D:
		return ArrayEvaluator{}, nil
	case VariantNoArray:
		return ComboEvaluator{}, nil
	}
	return nil, fmt.Errorf("unknown variant %q (use %q or %q)", name, VariantArray2D, VariantNoArray)
}
