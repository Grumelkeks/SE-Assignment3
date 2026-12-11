package poker

import (
	"math/rand/v2"
	"testing"
)

var evaluators = []HandEvaluator{ArrayEvaluator{}, ComboEvaluator{}}

func TestHandValExamples(t *testing.T) {
	tests := []struct {
		cards string
		want  HandVal
		tie   []int
	}{
		// examples from the lecture slides
		{"As Ah Ad Ac Qh", Poker, []int{14, 12}},
		{"6s 6c Tc Td Kd", TwoPairs, []int{10, 6, 13}},
		{"Kc Kh Ks Tc Ts", FullHouse, []int{13, 10}},
		{"Qc 8c 6c 4c 3c", Flush, []int{12, 8, 6, 4, 3}},
		{"2d 3c 4s 5d 6c", Straight, []int{6}},
		{"5c 6c 7c 8c 9c", StraightFlush, []int{9}},
		// Wikipedia table
		{"Tc Jc Qc Kc Ac", RoyalFlush, []int{14}},
		{"Qd Qh Qs 2c 9h", ThreeOfAKind, []int{12, 9, 2}},
		{"Jc Js 2d 5h 9c", OnePair, []int{11, 9, 5, 2}},
		{"Ah 3c 7d 9s Jc", HighCard, []int{14, 11, 9, 7, 3}},
		// special cases
		{"Ad 2c 3s 4d 5h", Straight, []int{5}},                // wheel
		{"Ah 2h 3h 4h 5h", StraightFlush, []int{5}},           // steel wheel
		{"Qs Kh Ad 2c 3s", HighCard, []int{14, 13, 12, 3, 2}}, // no wrap-around
		// 7 cards (Texas Hold'em)
		{"Ah Kh 2h 3h 4h 5h 9c", StraightFlush, []int{5}},
		{"9h Th Jh Qh Kh Ah 2c", RoyalFlush, []int{14}},
		{"Kc Kd Ks 9c 9d 9h 2s", FullHouse, []int{13, 9}},   // two triples
		{"Kc Kd Ks 9c 9d 4h 4s", FullHouse, []int{13, 9}},   // triple + two pairs
		{"Ac Ad 9c 9d 4h 4s 2c", TwoPairs, []int{14, 9, 4}}, // three pairs: kicker from 3rd pair
		{"7c 7d 7h 7s Kc Kd 2c", Poker, []int{7, 13}},
		{"2c 5c 9c Jc Kc Qc 3d", Flush, []int{13, 12, 11, 9, 5}}, // six suited cards
		{"5d 6c 7h 8s 9c Tc Jd", Straight, []int{11}},
		{"5c 6c 7c 8c 9d Tc Kc", Flush, []int{13, 10, 8, 7, 6}}, // flush beats straight, no SF
		{"Ac Kd 8h 7s 5c 3d 2h", HighCard, []int{14, 13, 8, 7, 5}},
	}
	for _, ev := range evaluators {
		for _, tt := range tests {
			s := ev.Evaluate(MustParseCards(tt.cards))
			if s.HandVal() != tt.want || !equalInts(s.TieBreak(), tt.tie) {
				t.Errorf("%s: %s = %v %v, want %v %v", ev.Name(), tt.cards, s.HandVal(), s.TieBreak(), tt.want, tt.tie)
			}
		}
	}
}

func TestInvalidHands(t *testing.T) {
	for _, ev := range evaluators {
		for _, cards := range []string{"As Kd", "As Ks Qs Js", "As As Ks Qs Js", "2c 3c 4c 5c 6c 7c 8c 9c"} {
			if s := ev.Evaluate(MustParseCards(cards)); s != InvalidScore || s.HandVal() != NotValid {
				t.Errorf("%s: %s should be NOTVALID, got %v", ev.Name(), cards, s.HandVal())
			}
		}
	}
}

func TestOrdering(t *testing.T) {
	better := [][2]string{
		{"As Ah Ad Ac 2h", "Ks Kh Kd Kc Ah"},
		{"Kc Kh Ks Tc Ts", "Qc Qh Qs Ac As"},
		{"Ac Ad Kc Kd 3h", "Ac Ad Kc Kd 2h"},
		{"6c 7c 8d 9d Th", "Ad 2c 3s 4d 5h"},
		{"Ah Kh 9h 4h 2h", "Ad Kd 9d 4d 2c"},
		{"2c 2d 3h 4s 5c", "Ac Kd Qh Js 9c"},
	}
	for _, ev := range evaluators {
		for _, p := range better {
			a, b := NewHand(ev, MustParseCards(p[0])...), NewHand(ev, MustParseCards(p[1])...)
			if a.CompareTo(b) != 1 || b.CompareTo(a) != -1 {
				t.Errorf("%s: %s should beat %s", ev.Name(), a, b)
			}
		}
		// same hand in different suits ties
		a, b := NewHand(ev, MustParseCards("Ac Ad Kc Kd 3h")...), NewHand(ev, MustParseCards("Ah As Kh Ks 3c")...)
		if a.CompareTo(b) != 0 {
			t.Errorf("%s: %s and %s should tie", ev.Name(), a, b)
		}
	}
}

func TestHandStartsNotValid(t *testing.T) {
	h := NewHand(ArrayEvaluator{}, MustParseCards("6s 6c Tc Td Kd")...)
	if h.handVal != NotValid {
		t.Fatalf("handVal should be initialised with NOTVALID, got %v", h.handVal)
	}
	if got := h.GetHandVal(); got != TwoPairs {
		t.Fatalf("GetHandVal = %v, want TWOPAIRS", got)
	}
}

// All 2,598,960 five-card hands: counts must match the known distribution and
// both variants must agree on every hand.
func TestAllFiveCardHands(t *testing.T) {
	if testing.Short() {
		t.Skip("exhaustive test skipped in -short mode")
	}
	want := map[HandVal]int{
		RoyalFlush: 4, StraightFlush: 36, Poker: 624, FullHouse: 3744, Flush: 5108,
		Straight: 10200, ThreeOfAKind: 54912, TwoPairs: 123552, OnePair: 1098240, HighCard: 1302540,
	}
	got := map[HandVal]int{}
	deck := NewDeck()
	hand := make([]Card, 5)
	forEachCombination(deck, 5, func(idx []int, _ uint64) {
		for i, j := range idx {
			hand[i] = deck[j]
		}
		a, b := ArrayEvaluator{}.Evaluate(hand), ComboEvaluator{}.Evaluate(hand)
		if a != b {
			t.Fatalf("variants disagree on %v: %v %v vs %v %v", hand, a.HandVal(), a.TieBreak(), b.HandVal(), b.TieBreak())
		}
		got[a.HandVal()]++
	})
	for v, n := range want {
		if got[v] != n {
			t.Errorf("%v: got %d hands, want %d", v, got[v], n)
		}
	}
}

// Random 7-card hands: both variants must return identical scores.
func TestVariantsAgreeOnRandomSevenCardHands(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 7))
	deck := NewDeck()
	n := 300_000
	if testing.Short() {
		n = 20_000
	}
	for range n {
		rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
		size := 5 + rng.IntN(3)
		a, b := ArrayEvaluator{}.Evaluate(deck[:size]), ComboEvaluator{}.Evaluate(deck[:size])
		if a != b {
			t.Fatalf("variants disagree on %v: %v %v vs %v %v", deck[:size], a.HandVal(), a.TieBreak(), b.HandVal(), b.TieBreak())
		}
	}
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func benchmarkEvaluator(b *testing.B, ev HandEvaluator, size int) {
	rng := rand.New(rand.NewPCG(1, 2))
	deck := NewDeck()
	hands := make([][]Card, 1024)
	for i := range hands {
		rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
		hands[i] = append([]Card(nil), deck[:size]...)
	}
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		ev.Evaluate(hands[i%len(hands)])
	}
}

func BenchmarkArray2D_5Cards(b *testing.B) { benchmarkEvaluator(b, ArrayEvaluator{}, 5) }
func BenchmarkNoArray_5Cards(b *testing.B) { benchmarkEvaluator(b, ComboEvaluator{}, 5) }
func BenchmarkArray2D_7Cards(b *testing.B) { benchmarkEvaluator(b, ArrayEvaluator{}, 7) }
func BenchmarkNoArray_7Cards(b *testing.B) { benchmarkEvaluator(b, ComboEvaluator{}, 7) }
