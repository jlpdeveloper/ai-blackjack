package main

import (
	"testing"
)

func TestScoreGame(t *testing.T) {
	tests := []struct {
		name           string
		players        []*Player
		expectedWinner string
	}{
		{
			name: "Single winner",
			players: []*Player{
				{Name: "P1", VisibleCards: []Card{{Value: 10}}},
				{Name: "P2", VisibleCards: []Card{{Value: 18}}},
				{Name: "P3", VisibleCards: []Card{{Value: 15}}},
			},
			expectedWinner: "P2",
		},
		{
			name: "Tie - first one wins (current implementation logic)",
			players: []*Player{
				{Name: "P1", VisibleCards: []Card{{Value: 18}}},
				{Name: "P2", VisibleCards: []Card{{Value: 18}}},
			},
			expectedWinner: "P1",
		},
		{
			name: "All bust",
			players: []*Player{
				{Name: "P1", VisibleCards: []Card{{Value: 22}}},
				{Name: "P2", VisibleCards: []Card{{Value: 25}}},
			},
			expectedWinner: "",
		},
		{
			name: "One bust, one valid",
			players: []*Player{
				{Name: "P1", VisibleCards: []Card{{Value: 22}}},
				{Name: "P2", VisibleCards: []Card{{Value: 10}}},
			},
			expectedWinner: "P2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			winner, _ := ScoreGame(tt.players)
			if winner != tt.expectedWinner {
				t.Errorf("ScoreGame() winner = %v, want %v", winner, tt.expectedWinner)
			}
		})
	}
}

func TestPlayTurn(t *testing.T) {
	t.Run("Player hits then stays", func(t *testing.T) {
		deck := NewDeck() // Default deck is 1-13 repeated
		p := &Player{
			Name: "TestPlayer",
			Strategy: func(p *Player, opponents []*Player) Action {
				if p.GetScore() < 10 {
					return "HIT"
				}
				return "STAY"
			},
		}

		PlayTurn(p, nil, deck)

		if len(p.HiddenCards) == 0 {
			t.Errorf("Expected player to have cards after HIT")
		}
		if p.GetScore() < 10 {
			t.Errorf("Expected score to be >= 10, got %d", p.GetScore())
		}
	})

	t.Run("Player stays immediately", func(t *testing.T) {
		deck := NewDeck()
		p := &Player{
			Name: "TestPlayer",
			Strategy: func(p *Player, opponents []*Player) Action {
				return "STAY"
			},
		}

		PlayTurn(p, nil, deck)

		if len(p.HiddenCards) != 0 {
			t.Errorf("Expected player to have 0 cards after immediate STAY, got %d", len(p.HiddenCards))
		}
	})
}
