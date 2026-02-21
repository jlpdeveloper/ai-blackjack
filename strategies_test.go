package main

import (
	"strings"
	"testing"
)

func TestTerminalPlayerStrategyHit(t *testing.T) {
	input := "HIT\n"
	r := strings.NewReader(input)
	strategy := NewTerminalPlayerStrategy(r)
	player := &Player{Name: "Test", VisibleCards: []Card{{Rank: "Ace", Suit: "Clubs", Value: 1}}}
	action := strategy(player, nil)
	if action != "HIT" {
		t.Errorf("expected HIT, got %s", action)
	}
}

func TestTerminalPlayerStrategyStay(t *testing.T) {
	input := "STAY\n"
	r := strings.NewReader(input)
	strategy := NewTerminalPlayerStrategy(r)
	player := &Player{Name: "Test", VisibleCards: []Card{{Rank: "Ace", Suit: "Clubs", Value: 1}}}
	action := strategy(player, nil)
	if action != "STAY" {
		t.Errorf("expected STAY, got %s", action)
	}
}

func TestTerminalPlayerStrategyInvalidThenValid(t *testing.T) {
	input := "INVALID\nHIT\n"
	r := strings.NewReader(input)
	strategy := NewTerminalPlayerStrategy(r)
	player := &Player{Name: "Test", VisibleCards: []Card{{Rank: "Ace", Suit: "Clubs", Value: 1}}}
	action := strategy(player, nil)
	if action != "HIT" {
		t.Errorf("expected HIT after invalid input, got %s", action)
	}
}

func TestRandomStrategy(t *testing.T) {
	random := NewRandomStrategy(0)
	hasStayed := false
	hasHit := false
	player := &Player{Name: "Test", VisibleCards: []Card{{Rank: "Ace", Suit: "Clubs", Value: 1}}}
	for i := 0; i < 100; i++ {
		action := random(player, nil)
		switch action {
		case "STAY":
			hasStayed = true
		case "HIT":
			hasHit = true
		}
	}
	if !hasHit || !hasStayed {
		t.Error("random strategy failed")
	}
}

func TestThresholdStrategyHit(t *testing.T) {
	threshold := NewThresholdStrategy(10)
	player := &Player{Name: "Test", VisibleCards: []Card{{Rank: "Ace", Suit: "Clubs", Value: 1}}}
	action := threshold(player, nil)
	if action != "HIT" {
		t.Error("threshold strategy failed")
	}

}

func TestThresholdStrategyStay(t *testing.T) {
	threshold := NewThresholdStrategy(2)
	player := &Player{Name: "Test", VisibleCards: []Card{{Rank: "King", Suit: "Clubs", Value: 10}}}
	action := threshold(player, nil)
	if action != "STAY" {
		t.Error("threshold strategy failed")
	}

}
