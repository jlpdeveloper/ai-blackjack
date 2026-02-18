package main

import "testing"

func TestDraw(t *testing.T) {
	deck := NewDeck()
	card := deck.Draw()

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
	for _, card := range deck.Cards {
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
	deck.Cards = deck.Cards[0:13]
	for _, rank := range ranks {
		found := false
		for _, card := range deck.Cards {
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
	card := deck.Draw()
	if card.Suit != "Diamonds" || card.Rank != "7" {
		t.Error("expected 7 of Diamonds, got ", card.Rank, " of ", card.Suit, "")
	}
}

func TestConcurrentDraw(t *testing.T) {
	deck := NewDeck()
	const numDraws = 10
	cards := make(chan Card, numDraws)

	for i := 0; i < numDraws; i++ {
		go func() {
			cards <- deck.Draw()
		}()
	}

	drawnCards := make(map[string]bool)
	for i := 0; i < numDraws; i++ {
		card := <-cards
		cardStr := card.String()
		if drawnCards[cardStr] {
			t.Errorf("Duplicate card drawn: %s", cardStr)
		}
		drawnCards[cardStr] = true
	}

	if len(deck.Cards) != 52-numDraws {
		t.Errorf("Expected %d cards remaining, got %d", 52-numDraws, len(deck.Cards))
	}
}
