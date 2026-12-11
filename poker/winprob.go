package poker

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"runtime"
	"sync"
)

// Limits for CalcWinProb.
const (
	MaxPlayers = 10
	MaxTalon   = 5
	boardSize  = 5
)

// DefaultIterations is the number of Monte Carlo samples used by CalcWinProb.
const DefaultIterations = 200_000

// DefaultExactLimit: heads-up situations with at most this many possible
// outcomes are enumerated exactly instead of being simulated.
const DefaultExactLimit = 2_000_000

// WinProbResult describes how a win probability was obtained.
type WinProbResult struct {
	Probability float64 // 0..1
	Exact       bool    // true: all outcomes enumerated, false: Monte Carlo
	Samples     int     // number of evaluated outcomes
}

// WinProbCalculator computes the probability of winning a Texas Hold'em hand.
// A split pot between k winners counts as 1/k of a win, so the returned
// value is the expected share of the pot (equity).
type WinProbCalculator struct {
	evaluator  HandEvaluator
	iterations int
	exactLimit int
	seed       uint64
}

// NewWinProbCalculator creates a calculator using the given evaluator and
// number of Monte Carlo iterations (<= 0 means DefaultIterations).
func NewWinProbCalculator(evaluator HandEvaluator, iterations int) *WinProbCalculator {
	if iterations <= 0 {
		iterations = DefaultIterations
	}
	return &WinProbCalculator{evaluator: evaluator, iterations: iterations, exactLimit: DefaultExactLimit, seed: 1}
}

// WithSeed sets the random seed (results are reproducible for a fixed seed).
func (c *WinProbCalculator) WithSeed(seed uint64) *WinProbCalculator {
	c.seed = seed
	return c
}

// WithExactLimit sets the maximum number of outcomes that are enumerated
// exactly (0 disables exact enumeration).
func (c *WinProbCalculator) WithExactLimit(limit int) *WinProbCalculator {
	c.exactLimit = limit
	return c
}

// CalcWinProb is the function from the assignment:
//
//	calcWinProb(↓ playerCards, ↓ talon, ↓ noOfPlayers) ↑ 0..1 (float)
//
// playerCards are the player's two hole cards, talon the community cards
// already on the table (0, 3, 4 or 5 – any number from 0 to 5 is accepted),
// noOfPlayers the number of players at the table including the player.
func CalcWinProb(playerCards, talon []Card, noOfPlayers int) (float64, error) {
	return NewWinProbCalculator(ArrayEvaluator{}, DefaultIterations).CalcWinProb(playerCards, talon, noOfPlayers)
}

// CalcWinProb returns the win probability in the range 0..1.
func (c *WinProbCalculator) CalcWinProb(playerCards, talon []Card, noOfPlayers int) (float64, error) {
	r, err := c.Calc(playerCards, talon, noOfPlayers)
	return r.Probability, err
}

// Calc returns the win probability together with how it was computed.
func (c *WinProbCalculator) Calc(playerCards, talon []Card, noOfPlayers int) (WinProbResult, error) {
	if len(playerCards) != 2 {
		return WinProbResult{}, fmt.Errorf("playerCards: need exactly 2 cards, got %d", len(playerCards))
	}
	if len(talon) > MaxTalon {
		return WinProbResult{}, fmt.Errorf("talon: at most %d cards, got %d", MaxTalon, len(talon))
	}
	if noOfPlayers < 1 || noOfPlayers > MaxPlayers {
		return WinProbResult{}, fmt.Errorf("noOfPlayers: must be between 1 and %d, got %d", MaxPlayers, noOfPlayers)
	}
	known := append(append([]Card(nil), playerCards...), talon...)
	if hasDuplicates(known) {
		return WinProbResult{}, errors.New("a card occurs more than once")
	}
	if noOfPlayers == 1 {
		return WinProbResult{Probability: 1, Exact: true, Samples: 1}, nil
	}

	s := newSituation(playerCards, talon, noOfPlayers)
	if noOfPlayers == 2 && c.exactLimit > 0 {
		if n := binom(len(s.rest), s.missing) * binom(len(s.rest)-s.missing, 2); n <= c.exactLimit {
			return c.exactHeadsUp(s), nil
		}
	}
	return c.monteCarlo(s), nil
}

// situation holds the known cards and the remaining deck.
type situation struct {
	player    [2]Card
	talon     []Card
	rest      []Card // cards not yet seen
	missing   int    // community cards still to come
	opponents int
}

func newSituation(playerCards, talon []Card, noOfPlayers int) situation {
	var used uint64
	for _, card := range append(append([]Card(nil), playerCards...), talon...) {
		used |= 1 << card.Index()
	}
	var rest []Card
	for _, card := range NewDeck() {
		if used&(1<<card.Index()) == 0 {
			rest = append(rest, card)
		}
	}
	return situation{
		player:    [2]Card{playerCards[0], playerCards[1]},
		talon:     append([]Card(nil), talon...),
		rest:      rest,
		missing:   boardSize - len(talon),
		opponents: noOfPlayers - 1,
	}
}

// share returns the player's share of the pot (1, 1/k on a k-way tie, or 0).
func share(player Score, opponents []Score) float64 {
	ties := 1
	for _, o := range opponents {
		if o > player {
			return 0
		}
		if o == player {
			ties++
		}
	}
	return 1 / float64(ties)
}

// exactHeadsUp enumerates every board completion and every opponent hand.
func (c *WinProbCalculator) exactHeadsUp(s situation) WinProbResult {
	var total float64
	var count int
	seven := make([]Card, 0, 7)
	forEachCombination(s.rest, s.missing, func(boardIdx []int, used uint64) {
		board := append(append(make([]Card, 0, boardSize), s.talon...), pick(s.rest, boardIdx)...)
		seven = append(append(seven[:0], s.player[:]...), board...)
		playerScore := c.evaluator.Evaluate(seven)
		opp := [1]Score{}
		for i := 0; i < len(s.rest); i++ {
			if used&(1<<i) != 0 {
				continue
			}
			for j := i + 1; j < len(s.rest); j++ {
				if used&(1<<j) != 0 {
					continue
				}
				seven = append(append(seven[:0], s.rest[i], s.rest[j]), board...)
				opp[0] = c.evaluator.Evaluate(seven)
				total += share(playerScore, opp[:])
				count++
			}
		}
	})
	return WinProbResult{Probability: total / float64(count), Exact: true, Samples: count}
}

// monteCarlo samples random boards and opponent hands. The work is split
// into a fixed number of chunks with their own seeds, so the result does not
// depend on the number of CPUs.
func (c *WinProbCalculator) monteCarlo(s situation) WinProbResult {
	const chunks = 32
	results := make([]float64, chunks)
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(runtime.NumCPU(), chunks) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for chunk := range jobs {
				n := c.iterations / chunks
				if chunk < c.iterations%chunks {
					n++
				}
				results[chunk] = c.simulate(s, n, rand.New(rand.NewPCG(c.seed, uint64(chunk))))
			}
		}()
	}
	for i := range chunks {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	var total float64
	for _, r := range results {
		total += r
	}
	return WinProbResult{Probability: total / float64(c.iterations), Samples: c.iterations}
}

func (c *WinProbCalculator) simulate(s situation, n int, rng *rand.Rand) float64 {
	deck := append([]Card(nil), s.rest...)
	need := s.missing + 2*s.opponents
	board := make([]Card, boardSize)
	copy(board, s.talon)
	seven := make([]Card, 7)
	opp := make([]Score, s.opponents)
	var total float64
	for range n {
		// partial Fisher-Yates shuffle: only the cards that are dealt
		for i := range need {
			j := i + rng.IntN(len(deck)-i)
			deck[i], deck[j] = deck[j], deck[i]
		}
		copy(board[len(s.talon):], deck[:s.missing])
		copy(seven[2:], board)

		seven[0], seven[1] = s.player[0], s.player[1]
		playerScore := c.evaluator.Evaluate(seven)
		for k := range s.opponents {
			seven[0], seven[1] = deck[s.missing+2*k], deck[s.missing+2*k+1]
			opp[k] = c.evaluator.Evaluate(seven)
		}
		total += share(playerScore, opp)
	}
	return total
}

// forEachCombination calls fn for every k-element index combination of
// cards; used is a bit mask of the chosen indices.
func forEachCombination(cards []Card, k int, fn func(idx []int, used uint64)) {
	idx := make([]int, k)
	var rec func(start, depth int, used uint64)
	rec = func(start, depth int, used uint64) {
		if depth == k {
			fn(idx, used)
			return
		}
		for i := start; i <= len(cards)-(k-depth); i++ {
			idx[depth] = i
			rec(i+1, depth+1, used|1<<i)
		}
	}
	rec(0, 0, 0)
}

func pick(cards []Card, idx []int) []Card {
	out := make([]Card, len(idx))
	for i, j := range idx {
		out[i] = cards[j]
	}
	return out
}

func binom(n, k int) int {
	if k < 0 || k > n {
		return 0
	}
	r := 1
	for i := 1; i <= k; i++ {
		r = r * (n - k + i) / i
	}
	return r
}
