package main

import "testing"

func TestPlayer_GetScore(t *testing.T) {
	player := &Player{Name: "Test", VisibleCards: []Card{{Rank: "Ace", Suit: "Clubs", Value: 1},
		{Rank: "King", Suit: "Clubs", Value: 10}}}
	score := player.GetScore()
	if score != 11 {
		t.Error("expected 11, got ", score)
	}
}

func TestPlayer_GetHand(t *testing.T) {
	player := &Player{Name: "Test", VisibleCards: []Card{{Rank: "Ace", Suit: "Clubs", Value: 1},
		{Rank: "King", Suit: "Clubs", Value: 10}}}
	hand := player.GetHand()
	if hand != "Ace of Clubs\nKing of Clubs\n" {
		t.Error("expected Ace of Clubs, King of Clubs, got ", hand)
	}
}

func TestPlayer_GetHand_WithHidden(t *testing.T) {
	player := &Player{Name: "Test",
		VisibleCards: []Card{{Rank: "Ace", Suit: "Clubs", Value: 1},
			{Rank: "King", Suit: "Clubs", Value: 10}},
		HiddenCards: []Card{{Rank: "2", Suit: "Clubs", Value: 2}}}
	hand := player.GetHand()
	if hand != "Ace of Clubs\nKing of Clubs\n" {
		t.Error("expected Ace of Clubs, King of Clubs, got ", hand)
	}
}

func TestPlayer_GetFullHand_WithHidden(t *testing.T) {
	player := &Player{Name: "Test",
		VisibleCards: []Card{{Rank: "Ace", Suit: "Clubs", Value: 1},
			{Rank: "King", Suit: "Clubs", Value: 10}},
		HiddenCards: []Card{{Rank: "2", Suit: "Clubs", Value: 2}}}
	hand := player.GetFullHand()
	if hand != "2 of Clubs\nAce of Clubs\nKing of Clubs\n" {
		t.Error("expected 2 of Clubs, Ace of Clubs, King of Clubs, got ", hand)
	}
}
