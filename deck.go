package main

import (
	"errors"
	"math/rand"
	"strconv"
	"sync"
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

type Deck struct {
	Cards []Card
	mu    sync.Mutex
}

func (d *Deck) Shuffle(seed int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	r := rand.New(rand.NewSource(seed))
	r.Shuffle(len(d.Cards), func(i, j int) { d.Cards[i], d.Cards[j] = d.Cards[j], d.Cards[i] })
}

func (d *Deck) Draw() Card {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.Cards) == 0 {
		panic(errors.New("no cards left in deck"))
	}
	card := d.Cards[0]
	d.Cards = d.Cards[1:]
	return card
}

func NewDeck() *Deck {
	var cards []Card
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
			cards = append(cards, card)
		}
	}
	return &Deck{Cards: cards}
}
