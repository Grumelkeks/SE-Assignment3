// Command server offers the Texas Hold'em backend as a JSON/HTTP API, e.g.
// for a Dart/Flutter frontend.
//
//	go run ./cmd/server -addr :8080
//
//	POST /api/winprob   {"playerCards":["As","Ah"],"talon":["Kd","7c","2h"],"noOfPlayers":3,"variant":"2d"}
//	POST /api/evaluate  {"cards":["As","Ah","Kd","Kc","2h"],"variant":"no2d"}
//	GET  /api/health
package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"time"

	"texasholdem/poker"
)

type winProbRequest struct {
	PlayerCards []string `json:"playerCards"`
	Talon       []string `json:"talon"`
	NoOfPlayers int      `json:"noOfPlayers"`
	Variant     string   `json:"variant"`    // "2d" (default) or "no2d"
	Iterations  int      `json:"iterations"` // optional, Monte Carlo samples
}

type winProbResponse struct {
	WinProbability float64 `json:"winProbability"`
	Exact          bool    `json:"exact"`
	Samples        int     `json:"samples"`
	Variant        string  `json:"variant"`
	DurationMs     float64 `json:"durationMs"`
}

type evaluateRequest struct {
	Cards   []string `json:"cards"`
	Variant string   `json:"variant"`
}

type evaluateResponse struct {
	HandVal  string `json:"handVal"`
	TieBreak []int  `json:"tieBreak"`
	Score    int    `json:"score"`
	Variant  string `json:"variant"`
}

const maxIterations = 2_000_000

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/winprob", handleWinProb)
	mux.HandleFunc("POST /api/evaluate", handleEvaluate)

	log.Printf("Texas Hold'em backend listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, withCORS(mux)))
}

func handleWinProb(w http.ResponseWriter, r *http.Request) {
	var req winProbRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	ev, err := poker.EvaluatorByName(req.Variant)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	player, err := poker.ParseCards(req.PlayerCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "playerCards: "+err.Error())
		return
	}
	talon, err := poker.ParseCards(req.Talon)
	if err != nil {
		writeError(w, http.StatusBadRequest, "talon: "+err.Error())
		return
	}
	if req.Iterations > maxIterations {
		req.Iterations = maxIterations
	}
	start := time.Now()
	res, err := poker.NewWinProbCalculator(ev, req.Iterations).Calc(player, talon, req.NoOfPlayers)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, winProbResponse{
		WinProbability: res.Probability,
		Exact:          res.Exact,
		Samples:        res.Samples,
		Variant:        ev.Name(),
		DurationMs:     float64(time.Since(start).Microseconds()) / 1000,
	})
}

func handleEvaluate(w http.ResponseWriter, r *http.Request) {
	var req evaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	ev, err := poker.EvaluatorByName(req.Variant)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	cards, err := poker.ParseCards(req.Cards)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	hand := poker.NewHand(ev, cards...)
	if hand.GetHandVal() == poker.NotValid {
		writeError(w, http.StatusBadRequest, "need 5 to 7 different cards")
		return
	}
	writeJSON(w, http.StatusOK, evaluateResponse{
		HandVal:  hand.GetHandVal().String(),
		TieBreak: hand.Score().TieBreak(),
		Score:    int(hand.Score()),
		Variant:  ev.Name(),
	})
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
