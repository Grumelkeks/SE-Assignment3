package poker

// HandVal is the enumeration type from the lecture (instead of Norvig's
// number codes). The order is the Wikipedia table read from bottom to top,
// so a larger value is a better hand.
type HandVal int

const (
	HighCard HandVal = iota
	OnePair
	TwoPairs
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	Poker
	StraightFlush
	RoyalFlush
	NotValid
)

var handValNames = [...]string{
	"HIGHCARD", "ONEPAIR", "TWOPAIRS", "THREEOFAKIND", "STRAIGHT", "FLUSH",
	"FULLHOUSE", "POKER", "STRAIGHTFLUSH", "ROYALFLUSH", "NOTVALID",
}

// AllHandVals lists the valid hand values from worst to best.
var AllHandVals = []HandVal{
	HighCard, OnePair, TwoPairs, ThreeOfAKind, Straight, Flush,
	FullHouse, Poker, StraightFlush, RoyalFlush,
}

func (v HandVal) String() string {
	if v < 0 || int(v) >= len(handValNames) {
		return "NOTVALID"
	}
	return handValNames[v]
}

// Score is the complete, comparable description of a hand, analogous to
// Norvig's tuple <7, 14, 12> for "four aces with a queen kicker": the HandVal
// followed by up to five tie-break rank values (2..14), packed into an int
// (4 bits per rank). A higher score is a better hand; equal scores tie.
type Score int

// InvalidScore marks a hand that cannot be evaluated.
const InvalidScore Score = -1

func makeScore(v HandVal, ranks ...int) Score {
	s := int(v)
	for i := range 5 {
		s <<= 4
		if i < len(ranks) {
			s |= ranks[i]
		}
	}
	return Score(s)
}

// HandVal extracts the hand category from the score.
func (s Score) HandVal() HandVal {
	if s < 0 {
		return NotValid
	}
	return HandVal(int(s) >> 20)
}

// TieBreak returns the tie-break rank values (Norvig tuple without the
// first element), e.g. [14 12] for four aces with a queen kicker.
func (s Score) TieBreak() []int {
	if s < 0 {
		return nil
	}
	var ranks []int
	for i := 4; i >= 0; i-- {
		if r := (int(s) >> (4 * i)) & 0xF; r != 0 {
			ranks = append(ranks, r)
		}
	}
	return ranks
}
