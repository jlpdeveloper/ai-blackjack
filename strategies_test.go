package main

import "testing"

func TestRandomStrategy(t *testing.T) {
	random := RandomStrategy(0)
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
	threshold := ThresholdStrategy(10)
	player := &Player{Name: "Test", VisibleCards: []Card{{Rank: "Ace", Suit: "Clubs", Value: 1}}}
	action := threshold(player, nil)
	if action != "HIT" {
		t.Error("threshold strategy failed")
	}

}

func TestThresholdStrategyStay(t *testing.T) {
	threshold := ThresholdStrategy(2)
	player := &Player{Name: "Test", VisibleCards: []Card{{Rank: "King", Suit: "Clubs", Value: 10}}}
	action := threshold(player, nil)
	if action != "STAY" {
		t.Error("threshold strategy failed")
	}

}
