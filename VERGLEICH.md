# Vergleich: Handbewertung mit und ohne 2-dimensionales Array

Beide Varianten implementieren dasselbe Interface `HandEvaluator` und liefern für 5 bis 7 Karten
einen vergleichbaren `Score` (HandVal + Tie-Break-Ränge, entspricht Norvigs Tupel `<7, 14, 12>`).
Die Klasse `Hand` (mit `handVal`, initialisiert mit `NOTVALID`, und `GetHandVal()`) sowie
`calcWinProb` funktionieren mit beiden Varianten gleichermaßen (Strategy-Pattern).

| | **mit 2-dim. Array** (`ArrayEvaluator`) | **ohne 2-dim. Array** (`ComboEvaluator`) |
|---|---|---|
| Datei | [poker/eval_array2d.go](poker/eval_array2d.go) | [poker/eval_noarray.go](poker/eval_noarray.go) |
| Idee | Karten werden einmal in die 5×14-Tabelle `handCalculator` eingetragen (Zeilen = Farben, Spalten = Ränge, plus ∑-Zeile und ∑-Spalte). Die Kategorie wird aus den Summen abgelesen (Spaltensumme 4 → Poker, Zeilensumme ≥ 5 → Flush, „11111" in der ∑-Zeile → Straße). | Peter Norvigs Ansatz: eine 5-Karten-Hand wird sortiert, gleiche Ränge werden gruppiert (Anzahl, Rang), Flush = alle Farben gleich, Straße = 5 verschiedene Ränge mit Abstand 4. Bei 7 Karten werden **alle 21 Kombinationen** à 5 Karten bewertet und die beste gewählt. |
| Aufwand pro 7-Karten-Hand | 1 Durchlauf über die Karten + feste Anzahl Durchläufe über 13 Spalten | 21 × (Sortieren + Gruppieren von 5 Karten) |
| Codeumfang (ohne Kommentare ca.) | ~110 Zeilen | ~80 Zeilen |

## 1. Korrektheit

Gemessen mit `go run ./cmd/compare -full7` (Intel i7-13700KF, Go 1.27.4):

* **Alle 2.598.960 Hände mit 5 Karten**: beide Varianten liefern die bekannte Verteilung exakt
  (4 Royal Flush, 36 Straight Flush, 624 Poker, … 1.302.540 High Card).
* **Alle 133.784.560 Hände mit 7 Karten**: beide Varianten liefern **exakt** die Anzahlen aus der
  Wikipedia-Tabelle der Vorlesungsfolien (4.324 Royal Flush, 37.260 Straight Flush, 224.848 Poker,
  3.473.184 Full House, 4.047.644 Flush, 6.180.020 Straße, 6.461.620 Drilling, 31.433.400 Zwei Paare,
  58.627.800 Ein Paar, 23.294.460 High Card).
* **1.000.000 zufällige 7-Karten-Hände**: 0 unterschiedliche Bewertungen (inkl. aller Tie-Break-Ränge).
* Die Unit-Tests (`go test ./...`) prüfen zusätzlich Sonderfälle: „Wheel" A-2-3-4-5, keine Straße
  über das Ass hinweg (Q-K-A-2-3), zwei Drillinge in 7 Karten (= Full House), drei Paare (Kicker aus
  dem dritten Paar), 6 Karten einer Farbe, Flush + Straße ohne Straight Flush, doppelte/zu wenige Karten
  (→ `NOTVALID`).

Fazit: Beide Varianten sind gleichwertig korrekt.

## 2. Geschwindigkeit

| Messung | mit 2-dim. Array | ohne 2-dim. Array | Faktor |
|---|---:|---:|---:|
| 1 Hand, **5 Karten** (`go test -bench`) | 205 ns | **133 ns** | 0,65× |
| 1 Hand, **7 Karten** (`go test -bench`) | **218 ns** | 2.037 ns | **9,3×** |
| 1 Mio. zufällige 7-Karten-Hände (1 Thread) | **0,24 s** | 2,08 s | 8,6× |
| alle 133,8 Mio. 7-Karten-Hände (24 Threads) | **6,0 s** | 56,7 s | 9,5× |
| `calcWinProb` AA, 2 Spieler, 200.000 Simulationen | **23 ms** | 171 ms | 7,4× |
| `calcWinProb` KQs, 6 Spieler, 200.000 Simulationen | **54 ms** | 468 ms | 8,7× |
| `calcWinProb` JT auf 9-8-2, 2 Spieler, exakt (1.070.190 Fälle) | **192 ms** | 1.779 ms | 9,3× |

Beobachtungen:

* **Bei genau 5 Karten ist die Variante ohne Array schneller.** Das Sortieren von 5 Zahlen ist billig,
  während die Array-Variante immer die ganze 5×14-Tabelle anlegt und für die Straßenerkennung
  (wie in der Vorlesung mit `contains("11111")`) einen String aufbaut.
* **Bei 7 Karten (dem eigentlichen Texas-Hold'em-Fall) ist die Array-Variante ca. 9× schneller**,
  weil sie alle 7 Karten in *einem* Durchlauf in die Tabelle einträgt, während die Variante ohne Array
  21 Teilhände bewerten muss. Ihr Aufwand wächst nicht mit der Zahl der möglichen Kombinationen.
* Da `calcWinProb` pro Simulation (Anzahl Spieler) × 7-Karten-Bewertungen durchführt, schlägt der
  Faktor fast 1:1 auf die Gewinnwahrscheinlichkeit durch. Beide Varianten liefern dabei (gleicher
  Zufalls-Seed) **bitgleich dieselben Wahrscheinlichkeiten**, z. B. 0,8514 für AA heads-up
  (Literatur: ≈ 85,2 %).

## 3. Lesbarkeit und Wartbarkeit

* **Mit 2-dim. Array**: Jede Handkategorie entspricht einer einfachen, anschaulichen Abfrage der
  Tabelle (`handCalculator[4][col] == 4`, `handCalculator[row][13] >= 5`). Die Tabelle lässt sich gut
  visualisieren (siehe Folien) und debuggen. Allerdings muss man für 7 Karten die Sonderfälle selbst
  bedenken: Straight Flush nur innerhalb der Flush-Zeile suchen, zwei Drillinge als Full House werten,
  bei drei Paaren den richtigen Kicker wählen, Zeilensumme `>= 5` statt `== 5`.
* **Ohne 2-dim. Array**: Die Bewertung einer 5-Karten-Hand ist sehr kompakt und nah an der Definition
  der Pokerregeln. Die 7-Karten-Erweiterung ist trivial („beste von 21") und daher kaum
  fehleranfällig – die Sonderfälle oben entstehen gar nicht. Der Preis ist die Laufzeit.

## 4. Fazit

Für das Backend (insbesondere `calcWinProb`, das sehr viele 7-Karten-Hände bewerten muss) ist die
**Variante mit 2-dimensionalem Array klar vorzuziehen** (≈ 9× schneller bei identischen Ergebnissen).
Sie ist daher die Standardvariante (`CalcWinProb`, API-Parameter `"variant": "2d"`). Die Variante ohne
Array bleibt als einfache, unabhängige Referenzimplementierung erhalten, mit der die Array-Variante
in den Tests gegengeprüft wird.

## Reproduzieren

```sh
go test ./...                              # Unit-Tests (inkl. aller 5-Karten-Hände)
go test -run xxx -bench . -benchmem ./poker/  # Mikro-Benchmarks
go run ./cmd/compare                       # Vergleich (ca. 5 s)
go run ./cmd/compare -full7                # zusätzlich alle 133,8 Mio. 7-Karten-Hände (ca. 1 min)
```

Die Zeiten hängen von der Hardware ab; die Verhältnisse zwischen den Varianten bleiben ähnlich.
