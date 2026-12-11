# Aufgabe 3: Texas Hold'em Backend in Go

Backend zur Bewertung von Texas-Hold'em-Händen und zur Berechnung der Gewinnwahrscheinlichkeit.

* **Prompts:** [PROMPTS.md](PROMPTS.md)
* **Vergleich der Varianten:** [VERGLEICH.md](VERGLEICH.md)

## Inhalt

| Pfad | Beschreibung |
|---|---|
| [poker/card.go](poker/card.go) | `Suit`, `Rank`, `Card`, Deck, Parser („As", „Td", „10h") |
| [poker/handval.go](poker/handval.go) | Aufzähltyp `HandVal` (HIGHCARD … ROYALFLUSH, NOTVALID) und vergleichbarer `Score` |
| [poker/hand.go](poker/hand.go) | Klasse `Hand` mit `handVal` (initial `NOTVALID`), `GetHandVal()`, `CompareTo()` |
| [poker/evaluator.go](poker/evaluator.go) | Interface `HandEvaluator` (gemeinsam für beide Varianten) |
| [poker/eval_array2d.go](poker/eval_array2d.go) | Variante **mit** 2-dim. Array `handCalculator[5][14]` (wie in der Vorlesung) |
| [poker/eval_noarray.go](poker/eval_noarray.go) | Variante **ohne** 2-dim. Array (Norvig, beste aus 21 Kombinationen) |
| [poker/winprob.go](poker/winprob.go) | `CalcWinProb(playerCards, talon, noOfPlayers) (float64, error)` |
| [cmd/compare](cmd/compare/main.go) | Vergleichsprogramm (Korrektheit + Laufzeit) |
| [cmd/server](cmd/server/main.go) | JSON/HTTP-API für ein (Flutter-)Frontend |

## calcWinProb

```go
p, err := poker.CalcWinProb(
    poker.MustParseCards("As Ah"),       // playerCards: 2 Karten des Spielers
    poker.MustParseCards("Kd 7c 2h"),    // talon: 0–5 Gemeinschaftskarten
    3,                                   // noOfPlayers: inkl. des Spielers (1–10)
)
// p ∈ [0, 1], hier ≈ 0.79
```

* Heads-up (2 Spieler) mit höchstens 2 Mio. möglichen Ausgängen (ab dem Flop) wird **exakt** aufgezählt,
  sonst wird mit 200.000 **Monte-Carlo**-Simulationen gerechnet (reproduzierbar über einen Seed,
  parallel auf allen CPU-Kernen).
* Bei Gleichstand mit *k* Gewinnern zählt die Hand als 1/*k* Sieg (Anteil am Pot).
* Mit `NewWinProbCalculator(evaluator, iterations)` kann die Variante und Genauigkeit gewählt werden.

## Ausführen

Voraussetzung: Go ≥ 1.24.

```sh
go test ./...              # Tests
go run ./cmd/compare       # Vergleich der beiden Varianten
go run ./cmd/server        # API auf http://localhost:8080
```

Beispiel-Request:

```sh
curl -X POST localhost:8080/api/winprob -H "Content-Type: application/json" \
  -d '{"playerCards":["As","Ah"],"talon":["Kd","7c","2h"],"noOfPlayers":3,"variant":"2d"}'
# {"winProbability":0.786…,"exact":false,"samples":200000,"variant":"mit 2-dim. Array","durationMs":…}

curl -X POST localhost:8080/api/evaluate -H "Content-Type: application/json" \
  -d '{"cards":["Kc","Kh","Ks","Tc","Ts"],"variant":"no2d"}'
# {"handVal":"FULLHOUSE","tieBreak":[13,10],"score":…,"variant":"ohne 2-dim. Array"}
```

`variant`: `"2d"` (Standard, mit 2-dim. Array) oder `"no2d"` (ohne 2-dim. Array).
