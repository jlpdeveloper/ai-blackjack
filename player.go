package main

import (
	"fmt"
	"log/slog"
)

type Player struct {
	Name         string
	VisibleCards []Card
	HiddenCards  []Card
	Strategy
}

func (p *Player) GetScore() uint8 {
	value := uint8(0)
	for _, card := range p.HiddenCards {
		value += card.Value
	}
	for _, card := range p.VisibleCards {
		value += card.Value
	}
	return value
}

func (p *Player) GetFullHand() string {
	hand := p.formatHand(p.HiddenCards)
	hand += p.GetHand()
	return hand
}
func (p *Player) GetHand() string {
	return p.formatHand(p.VisibleCards)
}

func (p *Player) AddCard(card Card) {
	logger := slog.Default()
	logger.Debug(fmt.Sprintf("Adding card: %s to %s's hand", card.String(), p.Name))
	p.HiddenCards = append(p.HiddenCards, card)
}

func (p *Player) formatHand(cards []Card) string {
	hand := ""
	for _, card := range cards {
		hand += card.String() + "\n"
	}
	return hand
}
