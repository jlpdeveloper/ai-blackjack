package main

import (
	"errors"
	"math/rand"
	"strconv"
)

type Card struct {
	Suit  string
	Rank  string
	Value uint8
}

func (c Card) String() string {
	return c.Rank + " of " + c.Suit
}

var suits = []string{"Clubs", "Diamonds", "Hearts", "Spades"}
var ranks = []string{"Ace", "2", "3", "4", "5", "6", "7", "8", "9", "10", "Jack", "Queen", "King"}

type Deck []Card

func (d *Deck) Shuffle(seed int64) {
	deck := *d
	r := rand.New(rand.NewSource(seed))
	r.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
}

func (d *Deck) Draw() (Card, error) {
	deck := *d
	if len(deck) == 0 {
		return Card{}, errors.New("deck is empty")
	}
	card := deck[0]
	deck = deck[1:]
	return card, nil
}

func NewDeck() Deck {
	var deck Deck
	for _, suit := range suits {
		for _, rank := range ranks {
			card := Card{suit, rank, 0}
			switch rank {
			case "Ace":
				card.Value = 1
			case "Jack", "Queen", "King":
				card.Value = 10
			default:
				v, _ := strconv.Atoi(rank)
				card.Value = uint8(v)
			}
			deck = append(deck, card)
		}
	}
	return deck
}
