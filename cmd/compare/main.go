// Command compare compares the two hand evaluation variants (with and
// without a 2-dimensional array): correctness (do they agree, do the counts
// match the known distributions?) and speed.
//
//	go run ./cmd/compare            # 5-card exhaustive + 1,000,000 random 7-card hands + calcWinProb
//	go run ./cmd/compare -full7     # additionally all 133,784,560 7-card hands (takes a few minutes)
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"runtime"
	"sync"
	"time"

	"texasholdem/poker"
)

var variants = []poker.HandEvaluator{poker.ArrayEvaluator{}, poker.ComboEvaluator{}}

// Known numbers of hands (5 cards: all C(52,5); 7 cards: Wikipedia table
// from the lecture slides, all C(52,7) hands).
var known5 = map[poker.HandVal]int{
	poker.RoyalFlush: 4, poker.StraightFlush: 36, poker.Poker: 624, poker.FullHouse: 3744,
	poker.Flush: 5108, poker.Straight: 10200, poker.ThreeOfAKind: 54912, poker.TwoPairs: 123552,
	poker.OnePair: 1098240, poker.HighCard: 1302540,
}

var known7 = map[poker.HandVal]int{
	poker.RoyalFlush: 4324, poker.StraightFlush: 37260, poker.Poker: 224848, poker.FullHouse: 3473184,
	poker.Flush: 4047644, poker.Straight: 6180020, poker.ThreeOfAKind: 6461620, poker.TwoPairs: 31433400,
	poker.OnePair: 58627800, poker.HighCard: 23294460,
}

func main() {
	samples := flag.Int("n", 1_000_000, "number of random 7-card hands")
	full7 := flag.Bool("full7", false, "evaluate all 133,784,560 7-card hands")
	flag.Parse()

	fmt.Printf("CPU: %d logical cores, %s\n\n", runtime.NumCPU(), runtime.Version())

	fmt.Println("== 1) Alle 2.598.960 Hände mit 5 Karten (single-threaded) ==")
	exhaustive(5, known5, 1)

	fmt.Printf("\n== 2) %d zufällige Hände mit 7 Karten (single-threaded) ==\n", *samples)
	random7(*samples)

	if *full7 {
		fmt.Printf("\n== 2b) Alle 133.784.560 Hände mit 7 Karten (%d Threads) ==\n", runtime.NumCPU())
		exhaustive(7, known7, runtime.NumCPU())
	}

	fmt.Println("\n== 3) calcWinProb mit beiden Varianten ==")
	winProb()
}

// exhaustive evaluates every k-card hand with both variants.
func exhaustive(k int, known map[poker.HandVal]int, threads int) {
	deck := poker.NewDeck()
	counts := make([]map[poker.HandVal]int, len(variants))
	for vi, ev := range variants {
		start := time.Now()
		counts[vi] = countAll(deck, k, ev, threads)
		fmt.Printf("%-18s %8.2f s\n", ev.Name()+":", time.Since(start).Seconds())
	}
	fmt.Printf("\n%-14s %12s %12s %12s  %s\n", "HandVal", "2-dim", "ohne 2-dim", "erwartet", "ok")
	allOK := true
	for i := len(poker.AllHandVals) - 1; i >= 0; i-- {
		v := poker.AllHandVals[i]
		ok := counts[0][v] == known[v] && counts[1][v] == known[v]
		allOK = allOK && ok
		fmt.Printf("%-14s %12d %12d %12d  %v\n", v, counts[0][v], counts[1][v], known[v], ok)
	}
	fmt.Println("alle Anzahlen korrekt:", allOK)
}

// countAll counts hand values of all k-card hands; the first card index is
// distributed over the threads.
func countAll(deck []poker.Card, k int, ev poker.HandEvaluator, threads int) map[poker.HandVal]int {
	jobs := make(chan int)
	var mu sync.Mutex
	total := map[poker.HandVal]int{}
	var wg sync.WaitGroup
	for range threads {
		wg.Add(1)
		go func() {
			defer wg.Done()
			local := make([]int, poker.NotValid+1)
			hand := make([]poker.Card, k)
			var rec func(start, depth int)
			rec = func(start, depth int) {
				if depth == k {
					local[ev.Evaluate(hand).HandVal()]++
					return
				}
				for i := start; i <= len(deck)-(k-depth); i++ {
					hand[depth] = deck[i]
					rec(i+1, depth+1)
				}
			}
			for first := range jobs {
				hand[0] = deck[first]
				rec(first+1, 1)
			}
			mu.Lock()
			for v, n := range local {
				total[poker.HandVal(v)] += n
			}
			mu.Unlock()
		}()
	}
	for i := 0; i <= len(deck)-k; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return total
}

func random7(n int) {
	rng := rand.New(rand.NewPCG(2026, 11))
	deck := poker.NewDeck()
	hands := make([][]poker.Card, n)
	for i := range hands {
		rng.Shuffle(len(deck), func(a, b int) { deck[a], deck[b] = deck[b], deck[a] })
		hands[i] = append([]poker.Card(nil), deck[:7]...)
	}
	scores := make([][]poker.Score, len(variants))
	for vi, ev := range variants {
		scores[vi] = make([]poker.Score, n)
		start := time.Now()
		for i, h := range hands {
			scores[vi][i] = ev.Evaluate(h)
		}
		d := time.Since(start)
		fmt.Printf("%-18s %8.3f s  (%6.0f ns/Hand)\n", ev.Name()+":", d.Seconds(), float64(d.Nanoseconds())/float64(n))
	}
	diff := 0
	counts := map[poker.HandVal]int{}
	for i := range hands {
		if scores[0][i] != scores[1][i] {
			diff++
		}
		counts[scores[0][i].HandVal()]++
	}
	fmt.Printf("unterschiedliche Bewertungen: %d von %d\n\n", diff, n)
	fmt.Printf("%-14s %10s %10s\n", "HandVal", "gemessen", "Wikipedia")
	for i := len(poker.AllHandVals) - 1; i >= 0; i-- {
		v := poker.AllHandVals[i]
		fmt.Printf("%-14s %9.4f%% %9.4f%%\n", v, 100*float64(counts[v])/float64(n), 100*float64(known7[v])/133784560)
	}
}

func winProb() {
	cases := []struct {
		player, talon string
		players       int
	}{
		{"As Ah", "", 2},
		{"7c 2d", "", 2},
		{"Kc Qc", "", 6},
		{"Jd Ts", "9c 8h 2s", 2},
		{"Jd Ts", "9c 8h 2s", 4},
		{"Ah Kh", "Qh 7h 2c 3d", 3},
	}
	fmt.Printf("%-8s %-16s %3s  %-26s %-26s\n", "Hand", "Talon", "n", "mit 2-dim. Array", "ohne 2-dim. Array")
	for _, c := range cases {
		fmt.Printf("%-8s %-16s %3d ", c.player, c.talon, c.players)
		for _, ev := range variants {
			start := time.Now()
			r, err := poker.NewWinProbCalculator(ev, poker.DefaultIterations).Calc(
				poker.MustParseCards(c.player), poker.MustParseCards(c.talon), c.players)
			if err != nil {
				panic(err)
			}
			method := "MC"
			if r.Exact {
				method = "exakt"
			}
			fmt.Printf(" %.4f %-5s %7.0f ms     ", r.Probability, method, float64(time.Since(start).Microseconds())/1000)
		}
		fmt.Println()
	}
}
