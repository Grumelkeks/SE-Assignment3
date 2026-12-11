package poker

// ComboEvaluator is the variant WITHOUT a 2-dimensional array.
//
// It follows Peter Norvig's approach ("Wild West Poker"): a single 5-card
// hand is described by sorting the rank values, grouping equal ranks by
// count and checking "all suits equal" (flush) and "five consecutive ranks"
// (straight). Texas Hold'em hands have up to 7 cards, so every 5-card
// combination (21 for 7 cards) is evaluated and the best one is taken.
// Only small one-dimensional arrays (the 5 cards / rank values) are used.
type ComboEvaluator struct{}

// Name implements HandEvaluator.
func (ComboEvaluator) Name() string { return "ohne 2-dim. Array" }

// Evaluate implements HandEvaluator.
func (ComboEvaluator) Evaluate(cards []Card) Score {
	n := len(cards)
	if n < 5 || n > 7 || hasDuplicates(cards) {
		return InvalidScore
	}
	best := InvalidScore
	var five [5]Card
	for a := 0; a < n; a++ {
		for b := a + 1; b < n; b++ {
			for c := b + 1; c < n; c++ {
				for d := c + 1; d < n; d++ {
					for e := d + 1; e < n; e++ {
						five = [5]Card{cards[a], cards[b], cards[c], cards[d], cards[e]}
						if s := evalFive(five); s > best {
							best = s
						}
					}
				}
			}
		}
	}
	return best
}

type rankGroup struct{ count, value int }

// evalFive is Norvig's hand_rank for exactly five cards.
func evalFive(h [5]Card) Score {
	// rank values sorted descending (insertion sort, 5 elements)
	var vals [5]int
	for i, c := range h {
		v := c.Rank().Value()
		j := i
		for j > 0 && vals[j-1] < v {
			vals[j] = vals[j-1]
			j--
		}
		vals[j] = v
	}

	flush := true
	for _, c := range h[1:] {
		if c.Suit() != h[0].Suit() {
			flush = false
			break
		}
	}

	// groups of equal ranks, sorted by (count, value) descending
	groups := make([]rankGroup, 0, 5)
	for i := 0; i < 5; {
		j := i
		for j < 5 && vals[j] == vals[i] {
			j++
		}
		g := rankGroup{count: j - i, value: vals[i]}
		k := len(groups)
		groups = append(groups, g)
		for k > 0 && groups[k-1].count < g.count {
			groups[k] = groups[k-1]
			k--
		}
		groups[k] = g
		i = j
	}

	straight, high := false, 0
	if len(groups) == 5 {
		if vals[0]-vals[4] == 4 {
			straight, high = true, vals[0]
		} else if vals == [5]int{14, 5, 4, 3, 2} { // wheel: ace counts as 1
			straight, high = true, 5
		}
	}

	tie := make([]int, len(groups))
	for i, g := range groups {
		tie[i] = g.value
	}

	switch {
	case straight && flush && high == Ace.Value():
		return makeScore(RoyalFlush, high)
	case straight && flush:
		return makeScore(StraightFlush, high)
	case groups[0].count == 4:
		return makeScore(Poker, tie...)
	case groups[0].count == 3 && groups[1].count == 2:
		return makeScore(FullHouse, tie...)
	case flush:
		return makeScore(Flush, vals[:]...)
	case straight:
		return makeScore(Straight, high)
	case groups[0].count == 3:
		return makeScore(ThreeOfAKind, tie...)
	case groups[0].count == 2 && groups[1].count == 2:
		return makeScore(TwoPairs, tie...)
	case groups[0].count == 2:
		return makeScore(OnePair, tie...)
	}
	return makeScore(HighCard, vals[:]...)
}
