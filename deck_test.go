package main

import "testing"

func TestDraw(t *testing.T) {
	deck := NewDeck()
	card, err := deck.Draw()
	if err != nil {
		t.Error(err)
	}
	if card.Rank != "Ace" {
		t.Error("expected Ace, got", card.Rank)
	}
	if card.Value != 1 {
		t.Error("expected 1, got", card.Value)
	}
	if card.Suit != "Clubs" {
		t.Error("expected Clubs, got", card.Suit)
	}
}

func TestSuits(t *testing.T) {
	suits := []string{"Clubs", "Diamonds", "Hearts", "Spades"}
	deck := NewDeck()
	for _, card := range deck {
		found := false
		for _, suit := range suits {
			if suit == card.Suit {
				found = true
			}
		}
		if !found {
			t.Error("suit not found:", card.Suit)
		}
	}
}

func TestRanks(t *testing.T) {
	ranks := []string{"Ace", "2", "3", "4", "5", "6", "7", "8", "9", "10", "Jack", "Queen", "King"}
	deck := NewDeck()
	deck = deck[0:13]
	for _, rank := range ranks {
		found := false
		for _, card := range deck {
			if rank == card.Rank {
				found = true
			}
		}
		if !found {
			t.Error("rank not found:", rank)
		}
	}
}

func TestShuffle(t *testing.T) {
	deck := NewDeck()
	deck.Shuffle(0)
	card, err := deck.Draw()
	if err != nil {
		t.Error(err)
	}
	if card.Suit != "Diamonds" || card.Rank != "7" {
		t.Error("expected 7 of Diamonds, got ", card.Rank, " of ", card.Suit, "")
	}
}
