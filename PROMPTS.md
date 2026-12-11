# Verwendete Prompts

Der gesamte Code und die Dokumentation in diesem Repository wurden mit **Claude Code**
(Modell: Claude Opus 5.5, in der VS-Code-Erweiterung) generiert.

## Prompt 1 (einziger Prompt)

> So I've given you a couple txt, jpg and one pdf. Can you Read the Aufgabe.jpg and do the assignment
> it provides while following the instructions.txt.

Dem Modell lagen dabei folgende Dateien im Repository als Kontext vor:

| Datei | Inhalt |
|---|---|
| [Aufgabe.jpg](Aufgabe.jpg) | Tafelbild der Aufgabenstellung (siehe Transkription unten) |
| [Instructions.txt](Instructions.txt) | Abgabemodalitäten (nur GitHub-Link; Repo muss Prompts und Beschreibung des Vergleichs enthalten) |
| [Example.txt](Example.txt) | Beispiel-Prompt aus der Vorlesung („Plane die Entwicklung einer App, die es erlaubt, die Gewinnwahrscheinlichkeit bei Texas Hold'em zu berechnen … Backend in Go 'objektorientiert' …") |
| `2026-11-30 2-dim.Arrays, Texas Hold'em hand eval.pdf` | Vorlesungsfolien: HandVal-Enum, Klasse `Hand` mit `handVal = NOTVALID` und `getHandVal()`, 2-dim. Array `handCalculator` mit ∑-Zeile/-Spalte, `isPoker()`, `isFlush()`, `isStraight()` mit `contains("11111")` |

### Transkription des Tafelbilds (Aufgabe.jpg)

```
Aufgabe 3: Texas Hold'em Backend in Go   (5 Punkte)

- Variante ohne 2-dim. Array / mit 2-d. Array (→ VL)                   3P
  + Vergleich
- calcWinProb(↓ playerCards, ↓ talon, ↓ noOfPlayers) ↑ 0..1 (float)    2P
```

Punkteverteilung: 3 Punkte für die beiden Varianten + Vergleich, 2 Punkte für `calcWinProb`.

## Wie der Prompt umgesetzt wurde

1. Go-Backend „objektorientiert" (Typen mit Methoden, Interface `HandEvaluator`, Klasse `Hand` wie in
   den Folien) im Paket [poker/](poker/).
2. **Variante mit 2-dim. Array** nach den Folien: [poker/eval_array2d.go](poker/eval_array2d.go).
3. **Variante ohne 2-dim. Array** (Norvig-Ansatz, beste aus allen 5-Karten-Kombinationen):
   [poker/eval_noarray.go](poker/eval_noarray.go).
4. **`calcWinProb(playerCards, talon, noOfPlayers)` → float64 in 0..1**:
   [poker/winprob.go](poker/winprob.go) (exakte Aufzählung, wenn heads-up und wenige Fälle, sonst
   Monte-Carlo-Simulation; Split-Pot zählt anteilig).
5. **Vergleich** beider Varianten (Korrektheit über alle 133,8 Mio. 7-Karten-Hände, Laufzeit,
   Lesbarkeit): Programm [cmd/compare](cmd/compare/main.go), Beschreibung in [VERGLEICH.md](VERGLEICH.md).
6. JSON/HTTP-API [cmd/server](cmd/server/main.go), damit ein Dart/Flutter-Frontend (siehe Example.txt)
   das Backend aufrufen kann.
