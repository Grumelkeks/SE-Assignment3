package poker

import (
	"math"
	"testing"
)

func TestCalcWinProbValidation(t *testing.T) {
	bad := []struct {
		player, talon string
		players       int
	}{
		{"As", "", 2},                     // one hole card
		{"As Kd Qh", "", 2},               // three hole cards
		{"As Kd", "2c 3c 4c 5c 6c 7c", 2}, // six community cards
		{"As Kd", "", 0},
		{"As Kd", "", MaxPlayers + 1},
		{"As Kd", "As 2c 3c", 2}, // duplicate
	}
	for _, b := range bad {
		if _, err := CalcWinProb(MustParseCards(b.player), MustParseCards(b.talon), b.players); err == nil {
			t.Errorf("expected error for %+v", b)
		}
	}
}

func TestCalcWinProbKnownValues(t *testing.T) {
	tests := []struct {
		name          string
		player, talon string
		players       int
		want, tol     float64
	}{
		{"alone", "2c 7d", "", 1, 1, 0},
		{"royal flush on river", "Ah Kh", "Qh Jh Th 2c 3d", 4, 1, 0},
		{"board plays royal flush: always split", "2c 3d", "Ah Kh Qh Jh Th", 2, 0.5, 0},
		{"pocket aces heads-up preflop (~85.2%)", "As Ah", "", 2, 0.852, 0.006},
		{"72o heads-up preflop (~34.6%)", "7c 2d", "", 2, 0.346, 0.006},
		{"pocket aces vs 9 opponents (~31.4%)", "As Ah", "", 10, 0.314, 0.01},
	}
	for _, ev := range evaluators {
		for _, tt := range tests {
			p, err := NewWinProbCalculator(ev, 100_000).CalcWinProb(MustParseCards(tt.player), MustParseCards(tt.talon), tt.players)
			if err != nil {
				t.Fatalf("%s: %v", tt.name, err)
			}
			if p < 0 || p > 1 || math.Abs(p-tt.want) > tt.tol+1e-12 {
				t.Errorf("%s (%s): got %.4f, want %.3f ± %.3f", tt.name, ev.Name(), p, tt.want, tt.tol)
			}
		}
	}
}

func TestExactAndMonteCarloAgree(t *testing.T) {
	player, talon := MustParseCards("Jd Ts"), MustParseCards("9c 8h 2s")
	exact, err := NewWinProbCalculator(ArrayEvaluator{}, 0).Calc(player, talon, 2)
	if err != nil || !exact.Exact {
		t.Fatalf("expected exact enumeration, got %+v, %v", exact, err)
	}
	mc, _ := NewWinProbCalculator(ArrayEvaluator{}, 200_000).WithExactLimit(0).Calc(player, talon, 2)
	if mc.Exact || math.Abs(mc.Probability-exact.Probability) > 0.005 {
		t.Errorf("exact %.4f vs Monte Carlo %.4f", exact.Probability, mc.Probability)
	}
}

func TestMonteCarloIsReproducible(t *testing.T) {
	player := MustParseCards("Kc Qc")
	a, _ := NewWinProbCalculator(ArrayEvaluator{}, 50_000).WithSeed(7).CalcWinProb(player, nil, 5)
	b, _ := NewWinProbCalculator(ArrayEvaluator{}, 50_000).WithSeed(7).CalcWinProb(player, nil, 5)
	if a != b {
		t.Errorf("same seed should give same result: %v vs %v", a, b)
	}
}
