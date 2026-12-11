package poker

import "strings"

// ArrayEvaluator is the variant WITH a 2-dimensional int array, as presented
// in the lecture ("2-dim. Arrays, Texas Hold'em hand eval", 2026-11-30).
//
// All cards are entered once into a 5x14 table (handCalculator): rows are the
// suits C, D, H, S, columns the ranks 2..A. Row 4 holds the column sums
// (how many cards of each rank), column 13 the row sums (how many cards of
// each suit). Every hand category can then be read directly from the sums:
//
//	POKER    – a column sum of 4         (handCalculator[4][col] == 4)
//	FLUSH    – a row sum of at least 5   (handCalculator[row][13] >= 5)
//	STRAIGHT – five consecutive non-zero column sums ("11111")
//
// Because the table is filled in one pass, all 7 cards of a Texas Hold'em
// hand are evaluated at once; no 5-card combinations have to be tried.
type ArrayEvaluator struct{}

const (
	sumRow = 4  // row index of the column sums (∑ row)
	sumCol = 13 // column index of the row sums (∑ column)
)

// handCalculator is the 2-dimensional array from the lecture.
type handCalculator [NumSuits + 1][NumRanks + 1]int

// Name implements HandEvaluator.
func (ArrayEvaluator) Name() string { return "mit 2-dim. Array" }

// Evaluate implements HandEvaluator.
func (ArrayEvaluator) Evaluate(cards []Card) Score {
	if len(cards) < 5 || len(cards) > 7 {
		return InvalidScore
	}
	var hc handCalculator
	for _, c := range cards {
		row, col := int(c.Suit()), int(c.Rank())
		if hc[row][col] != 0 { // duplicate card
			return InvalidScore
		}
		hc[row][col]++
		hc[row][sumCol]++
		hc[sumRow][col]++
		hc[sumRow][sumCol]++
	}
	return hc.evaluate()
}

func (hc *handCalculator) evaluate() Score {
	flushRow := hc.flushRow()
	if flushRow >= 0 {
		if high := hc.straightHigh(flushRow); high > 0 {
			if high == Ace.Value() {
				return makeScore(RoyalFlush, high)
			}
			return makeScore(StraightFlush, high)
		}
	}

	if quads := hc.ranksWithColSum(4); len(quads) > 0 {
		return makeScore(Poker, append(quads[:1], hc.kickers(1, quads[0])...)...)
	}

	trips := hc.ranksWithColSum(3)
	pairs := hc.ranksWithColSum(2)
	if len(trips) > 0 && len(trips)+len(pairs) >= 2 {
		// with 7 cards there can be two triples: the lower one is the pair
		pair := 0
		if len(trips) > 1 {
			pair = trips[1]
		}
		if len(pairs) > 0 && pairs[0] > pair {
			pair = pairs[0]
		}
		return makeScore(FullHouse, trips[0], pair)
	}

	if flushRow >= 0 {
		return makeScore(Flush, hc.ranksInRow(flushRow)[:5]...)
	}

	if high := hc.straightHigh(sumRow); high > 0 {
		return makeScore(Straight, high)
	}

	if len(trips) > 0 {
		return makeScore(ThreeOfAKind, append(trips[:1], hc.kickers(2, trips[0])...)...)
	}
	if len(pairs) >= 2 {
		return makeScore(TwoPairs, pairs[0], pairs[1], hc.kickers(1, pairs[0], pairs[1])[0])
	}
	if len(pairs) == 1 {
		return makeScore(OnePair, append(pairs[:1], hc.kickers(3, pairs[0])...)...)
	}
	return makeScore(HighCard, hc.kickers(5)...)
}

// flushRow returns the suit row whose row sum is at least 5, or -1
// (lecture: isFlush, handCalculator[row][13] == 5; with 7 cards >= 5).
func (hc *handCalculator) flushRow() int {
	for row := range NumSuits {
		if hc[row][sumCol] >= 5 {
			return row
		}
	}
	return -1
}

// straightHigh returns the value of the highest card of the best straight in
// the given row (sumRow for a normal straight, a suit row for a straight
// flush), or 0 if there is none.
//
// Like isStraight() in the lecture, the row is turned into a string of
// digits with the aces in front as well (for the wheel A-2-3-4-5), and the
// string is searched for "11111". Because 7 cards can contain a rank twice,
// each cell is written as 1 (present) or 0 (absent).
func (hc *handCalculator) straightHigh(row int) int {
	var buf [NumRanks + 1]byte
	buf[0] = presence(hc[row][Ace])
	for col := range NumRanks {
		buf[col+1] = presence(hc[row][col])
	}
	idx := strings.LastIndex(string(buf[:]), "11111")
	if idx < 0 {
		return 0
	}
	// string position p is rank value p+1 (position 0 = low ace = 1),
	// so the highest card of the straight at idx..idx+4 has value idx+5
	return idx + 5
}

func presence(n int) byte {
	if n > 0 {
		return '1'
	}
	return '0'
}

// ranksWithColSum returns the rank values (descending) whose column sum is
// exactly n (lecture: isPoker, handCalculator[4][col] == 4).
func (hc *handCalculator) ranksWithColSum(n int) []int {
	var ranks []int
	for col := NumRanks - 1; col >= 0; col-- {
		if hc[sumRow][col] == n {
			ranks = append(ranks, col+2)
		}
	}
	return ranks
}

// ranksInRow returns the rank values (descending) present in a suit row.
func (hc *handCalculator) ranksInRow(row int) []int {
	var ranks []int
	for col := NumRanks - 1; col >= 0; col-- {
		if hc[row][col] > 0 {
			ranks = append(ranks, col+2)
		}
	}
	return ranks
}

// kickers returns the n highest rank values present that are not excluded.
func (hc *handCalculator) kickers(n int, exclude ...int) []int {
	ranks := make([]int, 0, n)
outer:
	for col := NumRanks - 1; col >= 0 && len(ranks) < n; col-- {
		if hc[sumRow][col] == 0 {
			continue
		}
		for _, e := range exclude {
			if e == col+2 {
				continue outer
			}
		}
		ranks = append(ranks, col+2)
	}
	return ranks
}
