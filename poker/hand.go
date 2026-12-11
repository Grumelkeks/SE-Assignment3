package poker

import "strings"

// Hand is the class Hand from the lecture: it holds the cards and the
// instance variable handVal, which starts as NOTVALID and is computed by
// GetHandVal(). The evaluation algorithm is injected (strategy pattern), so
// the same Hand works with both variants.
type Hand struct {
	cards     []Card
	handVal   HandVal
	score     Score
	evaluator HandEvaluator
}

// NewHand creates a hand of 5 to 7 cards using the given evaluator.
func NewHand(evaluator HandEvaluator, cards ...Card) *Hand {
	return &Hand{
		cards:     append([]Card(nil), cards...),
		handVal:   NotValid,
		score:     InvalidScore,
		evaluator: evaluator,
	}
}

// Cards returns a copy of the cards of the hand.
func (h *Hand) Cards() []Card { return append([]Card(nil), h.cards...) }

// GetHandVal computes (once) and returns the value of the hand.
func (h *Hand) GetHandVal() HandVal {
	if h.handVal == NotValid {
		h.score = h.evaluator.Evaluate(h.cards)
		h.handVal = h.score.HandVal()
	}
	return h.handVal
}

// Score returns the complete comparable score of the hand.
func (h *Hand) Score() Score {
	h.GetHandVal()
	return h.score
}

// CompareTo returns 1 if h beats other, -1 if it loses and 0 on a tie.
func (h *Hand) CompareTo(other *Hand) int {
	a, b := h.Score(), other.Score()
	switch {
	case a > b:
		return 1
	case a < b:
		return -1
	}
	return 0
}

func (h *Hand) String() string {
	parts := make([]string, len(h.cards))
	for i, c := range h.cards {
		parts[i] = c.String()
	}
	return strings.Join(parts, " ") + " -> " + h.GetHandVal().String()
}
