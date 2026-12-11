// Package poker contains the Texas Hold'em backend: cards, hands, two
// interchangeable hand evaluators (with and without a 2-dimensional array)
// and the win probability calculation.
package poker

import (
	"fmt"
	"strings"
)

// Suit of a card. The order (Club, Diamond, Heart, Spade) is the row order
// of the 2-dimensional handCalculator array from the lecture.
type Suit int

const (
	Club Suit = iota
	Diamond
	Heart
	Spade
)

// NumSuits is the number of suits in a deck.
const NumSuits = 4

var suitLetters = "cdhs"

func (s Suit) String() string {
	if s < 0 || int(s) >= NumSuits {
		return "?"
	}
	return string(suitLetters[s])
}

// Rank of a card. Two has index 0, Ace has index 12 – the column order of the
// 2-dimensional handCalculator array from the lecture.
type Rank int

const (
	Two Rank = iota
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
	Ten
	Jack
	Queen
	King
	Ace
)

// NumRanks is the number of ranks in a deck.
const NumRanks = 13

var rankLetters = "23456789TJQKA"

// Value returns the Norvig rank value (2..14, Ace = 14).
func (r Rank) Value() int { return int(r) + 2 }

func (r Rank) String() string {
	if r < 0 || int(r) >= NumRanks {
		return "?"
	}
	return string(rankLetters[r])
}

// Card is an immutable playing card.
type Card struct {
	suit Suit
	rank Rank
}

// NewCard creates a card.
func NewCard(s Suit, r Rank) Card { return Card{suit: s, rank: r} }

// Suit returns the suit of the card.
func (c Card) Suit() Suit { return c.suit }

// Rank returns the rank of the card.
func (c Card) Rank() Rank { return c.rank }

// Index returns a unique number 0..51 for the card.
func (c Card) Index() int { return int(c.suit)*NumRanks + int(c.rank) }

// String returns the short notation, e.g. "As" (ace of spades) or "Td".
func (c Card) String() string { return c.rank.String() + c.suit.String() }

// ParseCard parses notations like "As", "td", "10h", "Kc".
func ParseCard(s string) (Card, error) {
	t := strings.TrimSpace(s)
	if strings.HasPrefix(t, "10") {
		t = "T" + t[2:]
	}
	if len(t) != 2 {
		return Card{}, fmt.Errorf("invalid card %q", s)
	}
	r := strings.IndexByte(rankLetters, strings.ToUpper(t[:1])[0])
	su := strings.IndexByte(suitLetters, strings.ToLower(t[1:])[0])
	if r < 0 || su < 0 {
		return Card{}, fmt.Errorf("invalid card %q", s)
	}
	return NewCard(Suit(su), Rank(r)), nil
}

// ParseCards parses a list of card notations.
func ParseCards(ss []string) ([]Card, error) {
	cards := make([]Card, 0, len(ss))
	for _, s := range ss {
		c, err := ParseCard(s)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, nil
}

// MustParseCards parses a space separated list like "As Kd 10h" and panics
// on error. Intended for tests and examples.
func MustParseCards(s string) []Card {
	cards, err := ParseCards(strings.Fields(s))
	if err != nil {
		panic(err)
	}
	return cards
}

// NewDeck returns all 52 cards in a fixed order.
func NewDeck() []Card {
	deck := make([]Card, 0, NumSuits*NumRanks)
	for s := range NumSuits {
		for r := range NumRanks {
			deck = append(deck, NewCard(Suit(s), Rank(r)))
		}
	}
	return deck
}

// hasDuplicates reports whether a card occurs more than once.
func hasDuplicates(cards []Card) bool {
	var seen uint64
	for _, c := range cards {
		bit := uint64(1) << c.Index()
		if seen&bit != 0 {
			return true
		}
		seen |= bit
	}
	return false
}
